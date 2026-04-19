package middleware

import "github.com/gin-gonic/gin"

func Permission() gin.HandlerFunc {
	return func(c *gin.Context) {
		// service-specific permission checks can be injected here
		c.Next()
	}
}
