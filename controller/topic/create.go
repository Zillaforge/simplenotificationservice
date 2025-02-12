package topic

import (
	cnt "SimpleNotificationService/constants"
	ctl "SimpleNotificationService/controller"
	"SimpleNotificationService/modules/converter"
	"SimpleNotificationService/modules/sns"
	util "SimpleNotificationService/utility"
	"SimpleNotificationService/utility/arn"
	"SimpleNotificationService/utility/response/render"
	"SimpleNotificationService/utility/validator"
	"encoding/json"
	"encoding/xml"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// CreateTopicInput ...
type CreateTopicInput struct {
	TopicName string                `form:"Name" binding:"required"`
	Attrs     []ctl.AttributeEntity `sns:"Attributes.entry"`
	Tags      []ctl.TagEntity       `sns:"Tags.member"`
}

// CreateTopicOutput ...
type CreateTopicOutput struct {
	XMLName           xml.Name             `xml:"CreateTopicResponse"`
	Xmlns             string               `xml:"xmlns,attr"`
	CreateTopicResult CreateTopicResult    `xml:"CreateTopicResult"`
	ResponseMetadata  ctl.ResponseMetadata `xml:"ResponseMetadata"`
}

// CreateTopicResult ...
type CreateTopicResult struct {
	TopicArn string `xml:"TopicArn"`
}

// AttrsHandler ...
func (c *CreateTopicInput) AttrsHandler(input []string) {
	c.Attrs = append(c.Attrs, ctl.AttributeEntity{
		Key:   input[0],
		Value: input[1],
	})
}

// TagsHandler ...
func (c *CreateTopicInput) TagsHandler(input []string) {
	c.Tags = append(c.Tags, ctl.TagEntity{
		Key:   input[0],
		Value: input[1],
	})
}

// CreateTopic ...
func CreateTopic(c *gin.Context) {
	zap.L().With(zap.String(cnt.Controller, "CreateTopic"), zap.String(cnt.RequestID, c.GetString(cnt.RequestID))).Debug(cnt.ControllerWork)
	input := &CreateTopicInput{}
	if err := c.ShouldBindWith(input, ctl.Custombinding); err != nil {
		zap.L().With(
			zap.String(cnt.Controller, "c.ShouldBindWith(...)"),
			zap.String(cnt.RequestID, c.GetString(cnt.RequestID)),
			zap.Any("obj", input),
		).Error(err.Error())
		util.ErrorWithType(c, http.StatusBadRequest, util.SNSErrXMLFormat, &util.Error{
			Type:    "Sender",
			Code:    "MalformedInput",
			Message: err.Error(),
		})
		return
	}
	modInput := &sns.CreateTopicInput{
		InputBase: sns.InputBase{
			BaseInfo: sns.BaseInfo{
				ProjectID: c.GetString(cnt.CtxProjectID),
				UserID:    c.GetString(cnt.CtxUserID),
				RequestID: c.GetString(cnt.RequestID),
			},
		},
		TopicName: input.TopicName,
	}
	if len(input.Tags) != 0 {
		tags, err := json.Marshal(input.Tags)
		if err != nil {
			zap.L().With(
				zap.String(cnt.Controller, "json.Marshal(...)"),
				zap.String(cnt.RequestID, c.GetString(cnt.RequestID)),
				zap.Any("v", input.Tags),
			).Error(err.Error())
			util.ErrorWithType(c, http.StatusBadRequest, util.SNSErrXMLFormat, &util.Error{
				Type:    "Sender",
				Code:    "InvalidParameter",
				Message: errors.New("Invalid parameter: Tags").Error(),
			})
			return
		}
		modInput.Tags = tags
	}
	err := converter.ConvertAttributes(input.Attrs, &modInput.Attributes)
	if err != nil {
		zap.L().With(
			zap.String(cnt.Controller, "sns.ConvertAttributes(...)"),
			zap.String(cnt.RequestID, c.GetString(cnt.RequestID)),
			zap.Any("a", input.Attrs),
			zap.Any("v", &modInput.Attributes),
		).Error(err.Error())
		util.ErrorWithType(c, http.StatusInternalServerError, util.SNSErrXMLFormat, &util.Error{
			Type:    "Sender",
			Code:    "Internal Server Error",
			Message: err.Error(),
		})
		return
	}
	if err = validator.Use().Struct(modInput); err != nil {
		util.ErrorWithType(c, http.StatusBadRequest, util.SNSErrXMLFormat, &util.Error{
			Type:    "Sender",
			Code:    "InvalidParameter",
			Message: err.Error(),
		})
		return
	}
	modOutput, err := sns.CreateTopic(modInput)
	if err != nil {
		zap.L().With(
			zap.String(cnt.Controller, "sns.CreateTopic(...)"),
			zap.String(cnt.RequestID, c.GetString(cnt.RequestID)),
			zap.Any("input", modInput),
		).Error(err.Error())
		util.ErrorWithType(c, http.StatusInternalServerError, util.SNSErrXMLFormat, &util.Error{
			Type:    "Sender",
			Code:    "Internal Server Error",
			Message: err.Error(),
		})
		return
	}
	render.XML(c, http.StatusOK, &CreateTopicOutput{
		Xmlns: cnt.AWSSNSDocsRef,
		CreateTopicResult: CreateTopicResult{
			TopicArn: arn.NewTopicArn(modInput.BaseInfo.ProjectID, modOutput.TopicName),
		},
		ResponseMetadata: ctl.ResponseMetadata{
			RequestID: c.GetString(cnt.RequestID),
		},
	})
}
