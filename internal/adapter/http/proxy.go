package http

import (
	"net/http"
	"net/http/httputil"
	"net/url"
	"path"
	"strings"

	"github.com/gin-gonic/gin"
)

func ReverseProxy(baseURL string) gin.HandlerFunc {
	return ReverseProxyWithRewrite(baseURL, "", "")
}

func ReverseProxyWithRewrite(baseURL, stripPrefix, addPrefix string) gin.HandlerFunc {
	target, err := url.Parse(baseURL)
	if err != nil {
		panic(err)
	}

	proxy := httputil.NewSingleHostReverseProxy(target)
	original := proxy.Director
	proxy.Director = func(req *http.Request) {
		original(req)

		p := req.URL.Path
		if stripPrefix != "" && strings.HasPrefix(p, stripPrefix) {
			p = strings.TrimPrefix(p, stripPrefix)
		}
		if addPrefix != "" {
			p = path.Join(addPrefix, p)
		}
		if !strings.HasPrefix(p, "/") {
			p = "/" + p
		}
		req.URL.Path = p
		req.Host = target.Host
	}

	return func(c *gin.Context) {
		proxy.ServeHTTP(c.Writer, c.Request)
	}
}
