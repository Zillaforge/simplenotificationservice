package middlewares

import (
	cnt "SimpleNotificationService/constants"

	"github.com/gin-gonic/gin"
	uuid "github.com/google/uuid"
	"go.uber.org/zap"
)

// RequestIDGenerator ...
func RequestIDGenerator(c *gin.Context) {
	zap.L().With(zap.String("request_id_gen", "RequestIDGenerator")).Debug(cnt.MiddlewareWork)
	uid, err := uuid.NewRandom()
	if err != nil {
		zap.L().With(zap.String("RequestIDGenerator", "uuid.NewRandom")).Error(err.Error())
		return
	}
	c.Set(cnt.RequestID, uid.String())
	c.Header(cnt.RequestID, uid.String())
	c.Next()
}
