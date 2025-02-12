package middlewares

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"pegasus-cloud.com/aes/toolkits/mviper"
)

// CORS return CORS of response
func CORS(c *gin.Context) {
	zap.L().With(zap.String(moduleName, "CORS")).Debug(debugClass)

	if c.GetHeader("Origin") != "" && mviper.GetString("simple_notification_service.http_attributes.access_control_allow.origin") == "" {
		c.Writer.Header().Set("Access-Control-Allow-Origin", c.GetHeader("Origin"))
	} else {
		c.Writer.Header().Set("Access-Control-Allow-Origin",
			mviper.GetString("simple_notification_service.http_attributes.access_control_allow.origin"))
	}
	c.Writer.Header().Set("Access-Control-Allow-Credentials",
		mviper.GetString("simple_notification_service.http_attributes.access_control_allow.credentials"))
	c.Writer.Header().Set("Access-Control-Allow-Headers",
		mviper.GetString("simple_notification_service.http_attributes.access_control_allow.headers"))
	c.Writer.Header().Set("Access-Control-Allow-Methods",
		mviper.GetString("simple_notification_service.http_attributes.access_control_allow.methods"))
	c.Writer.Header().Set("Access-Control-Expose-Headers",
		mviper.GetString("simple_notification_service.http_attributes.access_control.expose_headers"))
	if c.Request.Method == "OPTIONS" {
		c.JSON(http.StatusNoContent, "")
		return
	}
	c.Next()
}
