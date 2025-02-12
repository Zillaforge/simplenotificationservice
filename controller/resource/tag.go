package resource

import (
	cnt "SimpleNotificationService/constants"
	ctl "SimpleNotificationService/controller"
	"SimpleNotificationService/modules/sns"
	util "SimpleNotificationService/utility"
	"SimpleNotificationService/utility/arn"
	"SimpleNotificationService/utility/response/render"
	"encoding/xml"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// TagResourceInput ...
type TagResourceInput struct {
	ResourceArn string          `form:"ResourceArn" binding:"required"`
	Tags        []ctl.TagEntity `sns:"Tags.Member,Tags.Tag" binding:"required"`
}

// TagResourceOutput ...
type TagResourceOutput struct {
	XMLName           xml.Name             `xml:"TagResourceResponse"`
	Xmlns             string               `xml:"xmlns,attr"`
	TagResourceResult xml.Name             `xml:"TagResourceResult"`
	ResponseMetadata  ctl.ResponseMetadata `xml:"ResponseMetadata"`
}

// TagsHandler ...
func (c *TagResourceInput) TagsHandler(input []string) {
	c.Tags = append(c.Tags, ctl.TagEntity{
		Key:   input[0],
		Value: input[1],
	})
}

// TagResource ...
func TagResource(c *gin.Context) {
	input := &TagResourceInput{}
	requestID := c.GetString(cnt.RequestID)
	zap.L().With(zap.String(cnt.Controller, "TagResource"), zap.String(cnt.RequestID, requestID)).Debug(cnt.ControllerWork)

	if err := c.ShouldBindWith(input, ctl.Custombinding); err != nil {
		util.ErrorWithType(c, http.StatusBadRequest, util.SNSErrXMLFormat, &util.Error{
			Type:    "Sender",
			Code:    "MalformedInput",
			Message: err.Error(),
		})
		return
	}

	// parse ResourceArn
	// ResourceArn example: arn:aws:sns:<Region>:<ProjectID>:<TopicName>
	arnResult, err := arn.ParseResourceArn(input.ResourceArn)
	if err != nil {
		zap.L().With(zap.String(cnt.Controller, "sns.ParseResourceArn(...)"), zap.String(cnt.RequestID, requestID), zap.String("ResourceArn", input.ResourceArn)).Error(err.Error())
		util.ErrorWithType(c, http.StatusBadRequest, util.SNSErrXMLFormat, &util.Error{
			Type:    "Sender",
			Code:    "Bad Request",
			Message: err.Error(),
		})
		return
	}

	// check the projectID same as certificate projectID
	if arnResult.ProjectID != c.GetString(cnt.CtxProjectID) {
		zap.L().With(zap.String(cnt.Controller, "check ProjectID"), zap.String(cnt.RequestID, requestID), zap.String("arnInfo.ProjectID", arnResult.ProjectID)).Error(cnt.ProjectNotFoundErr)
		util.ErrorWithType(c, http.StatusBadRequest, util.SNSErrXMLFormat, &util.Error{
			Type:    "Sender",
			Code:    "Forbidden",
			Message: cnt.ProjectNotFoundErr,
		})
		return
	}

	// call TagResource sns module
	tagResourceInput := &sns.TagResourceInput{
		InputBase: sns.InputBase{
			BaseInfo: sns.BaseInfo{
				ProjectID: arnResult.ProjectID,
				RequestID: requestID,
			},
		},
		TopicName: arnResult.TopicName,
		Tags:      input.Tags,
	}

	if err := sns.TagResource(tagResourceInput); err != nil {
		zap.L().With(zap.String(cnt.Controller, "sns.TagResource(...)"), zap.Any("tagResourceInput", tagResourceInput), zap.String(cnt.RequestID, requestID)).Error(err.Error())
		util.ErrorWithType(c, http.StatusInternalServerError, util.SNSErrXMLFormat, &util.Error{
			Type:    "Sender",
			Code:    "Internal Server Error",
			Message: err.Error(),
		})
		return
	}

	render.XML(c, http.StatusOK, &TagResourceOutput{
		Xmlns: cnt.AWSSNSDocsRef,
		ResponseMetadata: ctl.ResponseMetadata{
			RequestID: c.GetString(cnt.RequestID),
		},
	})
}
