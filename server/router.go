package server

import (
	"github.com/gin-gonic/gin"

	cnt "SimpleNotificationService/constants"
	mid "SimpleNotificationService/middlewares"
)

func router() *gin.Engine {
	gin.SetMode(gin.DebugMode)
	router := gin.Default()
	router.Use(mid.ResponseWithVersion, mid.RequestIDGenerator, mid.CORS)
	router.UseRawPath = true
	router.UnescapePathValues = false
	router.Group(cnt.APIPrefix + cnt.APIVersion)

	router.Use(mid.SNSUrlParser)
	router.Use(mid.RequestVerification)
	router.NoRoute(SNSOperations)

	return router
}
