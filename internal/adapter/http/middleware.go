package http

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	wrapper "dift_backend_auth_go/gateway-service/internal/wrapper"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type resilientHTTPClient struct {
	client  *http.Client
	breaker *wrapper.CircuitBreaker
	cache   *wrapper.BoolCache
}

func newResilientHTTPClient(name string, timeout time.Duration) *resilientHTTPClient {
	if timeout <= 0 {
		timeout = 3 * time.Second
	}
	return &resilientHTTPClient{
		client:  &http.Client{Timeout: timeout},
		breaker: wrapper.NewCircuitBreaker(name, 3*time.Second, 10),
		cache:   wrapper.NewBoolCache(10000, 10*time.Second),
	}
}

func (c *resilientHTTPClient) Do(req *http.Request) (*http.Response, error) {
	var resp *http.Response
	cfg := wrapper.DefaultRetryConfig(2, 100*time.Millisecond, 300*time.Millisecond)

	err := c.breaker.Do(func() error {
		return wrapper.RetryDo(req.Context(), cfg, func(retryCtx context.Context) error {
			return wrapper.DoWithTimeout(retryCtx, 2*time.Second, func(timeoutCtx context.Context) error {
				r := req.Clone(timeoutCtx)
				var reqErr error
				resp, reqErr = c.client.Do(r)
				return reqErr
			})
		})
	})
	if err != nil {
		return nil, err
	}
	return resp, nil
}

func (c *resilientHTTPClient) GetCachedBool(key string) (bool, bool) {
	return wrapper.CacheGetBool(c.cache, key)
}

func (c *resilientHTTPClient) SetCachedBool(key string, value bool, ttl time.Duration) {
	wrapper.CacheSetBool(c.cache, key, value, ttl)
}

var (
	authClient = newResilientHTTPClient("gateway-auth", 3*time.Second)
	permClient = newResilientHTTPClient("gateway-userrole-permission", 3*time.Second)
)

var httpLogger = wrapper.NewJSONLogger(wrapper.LevelInfo)

var (
	requestCounter = wrapper.NewRequestCounter("gateway_service_http_requests_total", "Total HTTP requests")
	requestLatency = wrapper.NewRequestLatency("gateway_service_http_request_duration_seconds", "HTTP request latency")
	httpTracer     = wrapper.GlobalTracer("gateway-service-http")
)

func RequestIDMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		requestID := c.GetHeader("X-Request-ID")
		if requestID == "" {
			requestID = uuid.NewString()
		}
		c.Set("request_id", requestID)
		c.Header("X-Request-ID", requestID)
		c.Next()
	}
}

func AccessLogMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		path := c.FullPath()
		if path == "" {
			path = c.Request.URL.Path
		}
		spanName := c.Request.Method + " " + path
		traceCtx, span := wrapper.StartTraceSpan(httpTracer, c.Request.Context(), spanName)
		c.Request = c.Request.WithContext(traceCtx)

		start := time.Now()
		c.Next()
		latency := time.Since(start)
		httpLogger.Info("http_request",
			wrapper.LogField("request_id", c.GetString("request_id")),
			wrapper.LogField("method", c.Request.Method),
			wrapper.LogField("path", c.FullPath()),
			wrapper.LogField("status", c.Writer.Status()),
			wrapper.LogField("latency_ms", latency.Milliseconds()),
			wrapper.LogField("ip", c.ClientIP()),
		)
		status := strconv.Itoa(c.Writer.Status())
		requestCounter.Inc(c.Request.Method, path, status)
		requestLatency.Observe(latency.Seconds(), c.Request.Method, path)
		wrapper.TraceSetAttrs(span, wrapper.TraceAttr("http.status_code", c.Writer.Status()), wrapper.TraceAttr("http.latency_ms", latency.Milliseconds()), wrapper.TraceAttr("http.path", path))
		if c.Writer.Status() >= 500 {
			wrapper.TraceSetError(span, "server_error")
		}
		wrapper.TraceEnd(span)
	}
}

func RecoveryMiddleware() gin.HandlerFunc {
	return gin.CustomRecovery(func(c *gin.Context, recovered any) {
		httpLogger.Error("panic_recovered",
			wrapper.LogField("request_id", c.GetString("request_id")),
			wrapper.LogField("error", recovered),
		)
		writeError(c, http.StatusInternalServerError, "internal_error", "internal server error")
	})
}

func RateLimitMiddleware() gin.HandlerFunc {
	limiter, extractor := wrapper.NewIPSlidingWindow(300, time.Minute)

	return func(c *gin.Context) {
		if isHealthEndpoint(c.Request.URL.Path) {
			c.Next()
			return
		}

		result, err := wrapper.Allow(limiter, c.Request.Context(), wrapper.LimitKey(extractor, c.Request))
		if err != nil {
			httpLogger.Warn("rate_limit_unavailable", wrapper.LogField("error", err.Error()))
			c.Next()
			return
		}

		c.Header("X-RateLimit-Limit", strconv.Itoa(result.Limit))
		c.Header("X-RateLimit-Remaining", strconv.Itoa(result.Remaining))
		if result.RetryAfter > 0 {
			c.Header("Retry-After", strconv.Itoa(int(result.RetryAfter.Seconds())))
		}

		if !result.Allowed {
			writeError(c, http.StatusTooManyRequests, "rate_limit_exceeded", "too many requests")
			return
		}
		c.Next()
	}
}

func isHealthEndpoint(path string) bool {
	return path == "/health" || path == "/ready" || path == "/metrics"
}

func SecurityHeadersMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("X-Frame-Options", "DENY")
		c.Header("Referrer-Policy", "no-referrer")
		c.Header("X-XSS-Protection", "1; mode=block")
		c.Next()
	}
}

func BodyLimitMiddleware(maxBytes int64) gin.HandlerFunc {
	if maxBytes <= 0 {
		maxBytes = 2 << 20
	}
	return func(c *gin.Context) {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBytes)
		c.Next()
	}
}

func AuthnMiddleware(authServiceURL string) gin.HandlerFunc {
	verifyURL := strings.TrimRight(authServiceURL, "/") + "/api/v1/me"

	return func(c *gin.Context) {
		authz := c.GetHeader("Authorization")
		if !strings.HasPrefix(authz, "Bearer ") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "missing bearer token"})
			return
		}

		req, err := http.NewRequestWithContext(c.Request.Context(), http.MethodGet, verifyURL, nil)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid auth request"})
			return
		}
		req.Header.Set("Authorization", authz)
		req.Header.Set("X-Request-ID", c.GetString("request_id"))

		resp, err := authClient.Do(req)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "auth service unavailable"})
			return
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			body, _ := io.ReadAll(resp.Body)
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "token invalid", "detail": string(body)})
			return
		}

		var me struct {
			ID string `json:"id"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&me); err != nil || strings.TrimSpace(me.ID) == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid auth profile response"})
			return
		}

		c.Set("principal_user_id", me.ID)
		c.Next()
	}
}

func RequirePermission(userRoleURL, permission string) gin.HandlerFunc {
	base := strings.TrimRight(userRoleURL, "/")

	return func(c *gin.Context) {
		userID := c.GetString("principal_user_id")
		if userID == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "missing principal"})
			return
		}

		ok, err := checkPermission(c.Request.Context(), base, userID, permission)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "permission service unavailable"})
			return
		}
		if !ok {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "insufficient permission"})
			return
		}
		c.Next()
	}
}

func RequireOwnerOrPermission(userRoleURL, permission string, ownerIDExtractor func(c *gin.Context) string) gin.HandlerFunc {
	base := strings.TrimRight(userRoleURL, "/")

	return func(c *gin.Context) {
		userID := c.GetString("principal_user_id")
		if userID == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "missing principal"})
			return
		}

		ownerID := ownerIDExtractor(c)
		if ownerID != "" && ownerID == userID {
			c.Next()
			return
		}

		ok, err := checkPermission(c.Request.Context(), base, userID, permission)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "permission service unavailable"})
			return
		}
		if !ok {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "insufficient permission"})
			return
		}
		c.Next()
	}
}

func OwnerFromWildcardParam(param string) func(c *gin.Context) string {
	return func(c *gin.Context) string {
		raw := strings.Trim(c.Param(param), "/")
		if raw == "" {
			return ""
		}
		parts := strings.Split(raw, "/")
		if len(parts) == 0 {
			return ""
		}
		return parts[0]
	}
}

func checkPermission(ctx context.Context, baseURL, userID, permission string) (bool, error) {
	cacheKey := fmt.Sprintf("%s|%s", userID, permission)
	if v, ok := permClient.GetCachedBool(cacheKey); ok {
		return v, nil
	}

	escapedPermission := url.PathEscape(permission)
	endpoint := baseURL + "/api/v1/userroles/" + userID + "/permissions/" + escapedPermission
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return false, err
	}
	resp, err := permClient.Do(req)
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		permClient.SetCachedBool(cacheKey, false, 10*time.Second)
		return false, nil
	}
	var out struct {
		HasPermission bool `json:"has_permission"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return false, err
	}
	permClient.SetCachedBool(cacheKey, out.HasPermission, 10*time.Second)
	return out.HasPermission, nil
}
