package controller

import (
	"SimpleNotificationService/utility"
	"net/http"

	"github.com/gin-gonic/gin"
)

type response struct {
	URI    string      `json:"uri"`
	Header http.Header `json:"header"`
	Body   []byte      `json:"body"`
}

// Al ...
func All(c *gin.Context) {
	body, _ := c.GetRawData()

	utility.ResponseWithType(c, http.StatusOK, response{
		URI:    c.Request.RequestURI,
		Header: c.Request.Header,
		Body:   body,
	})
}
