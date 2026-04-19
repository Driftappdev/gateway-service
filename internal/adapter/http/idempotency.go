package http

import (
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

type idempotencyRecord struct {
	status int
	body   []byte
	exp    time.Time
}

var idempotencyStore sync.Map

func IdempotencyMiddleware(ttl time.Duration) gin.HandlerFunc {
	if ttl <= 0 {
		ttl = 10 * time.Minute
	}
	return func(c *gin.Context) {
		if c.Request.Method != http.MethodPost && c.Request.Method != http.MethodPut && c.Request.Method != http.MethodPatch && c.Request.Method != http.MethodDelete {
			c.Next()
			return
		}
		key := c.GetHeader("Idempotency-Key")
		if key == "" {
			c.Next()
			return
		}
		h := sha256.Sum256([]byte(c.Request.Method + ":" + c.FullPath() + ":" + key))
		cacheKey := hex.EncodeToString(h[:])
		if v, ok := idempotencyStore.Load(cacheKey); ok {
			rec := v.(idempotencyRecord)
			if time.Now().Before(rec.exp) {
				if len(rec.body) > 0 {
					c.Data(rec.status, "application/json", rec.body)
				} else {
					c.Status(rec.status)
				}
				c.Abort()
				return
			}
			idempotencyStore.Delete(cacheKey)
		}

		bw := &bodyWriter{ResponseWriter: c.Writer}
		c.Writer = bw
		c.Next()
		if c.Writer.Status() >= 200 && c.Writer.Status() < 300 {
			idempotencyStore.Store(cacheKey, idempotencyRecord{status: c.Writer.Status(), body: bw.body, exp: time.Now().Add(ttl)})
		}
	}
}

type bodyWriter struct {
	gin.ResponseWriter
	body []byte
}

func (w *bodyWriter) Write(b []byte) (int, error) {
	w.body = append(w.body, b...)
	return w.ResponseWriter.Write(b)
}
