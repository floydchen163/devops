package metrics

import (
	"github.com/gin-gonic/gin"
	"net/http"
)

// prometheus 监控
func PromHandler(handler http.Handler) gin.HandlerFunc {
	return func(c *gin.Context) {
		handler.ServeHTTP(c.Writer, c.Request)
	}
}