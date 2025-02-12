package middlewares

import (
	cnt "SimpleNotificationService/constants"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// RequestIDGenerator ...
func ResponseWithVersion(c *gin.Context) {
	zap.L().With(zap.String(cnt.Middleware, "ResponseWithVersion")).Debug(cnt.MiddlewareWork)
	c.Header(cnt.VersionID, cnt.Version)
	c.Next()
}
