package render

import (
	"github.com/gin-gonic/gin"
)

func XML(c *gin.Context, code int, object interface{}) {
	c.Render(code, CustomXML{Data: object})
}
