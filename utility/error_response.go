package utility

import (
	cnt "SimpleNotificationService/constants"
	"SimpleNotificationService/utility/response/render"
	"encoding/xml"

	"github.com/gin-gonic/gin"
)

const (
	// SNSErrXMLFormat ...
	SNSErrXMLFormat = "SNSErrXMLFormat"
)

// SNSErrorResponse define the sns error response outermost layer structure
type SNSErrorResponse struct {
	XMLName   xml.Name `xml:"ErrorResponse"`
	Text      string   `xml:",chardata"`
	Xmlns     string   `xml:"xmlns,attr"`
	Error     *Error   `xml:"Error,omitempty"`
	RequestID string   `xml:"RequestId"`
}

// Error define the sns error response inner layer structure
type Error struct {
	Type    string `xml:"Type,omitempty"`
	Code    string `xml:"Code,omitempty"`
	Message string `xml:"Message,omitempty"`
}

// ErrorWithType ...
func ErrorWithType(c *gin.Context, statuscode int, errType string, err *Error) {
	switch errType {
	case SNSErrXMLFormat:
		render.XML(c, statuscode, &SNSErrorResponse{
			Xmlns:     cnt.AWSSNSDocsRef,
			Error:     err,
			RequestID: c.GetString(cnt.RequestID),
		})
		c.Abort()
	}
}
