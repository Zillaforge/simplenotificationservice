package resource

import (
	cnt "SimpleNotificationService/constants"
	ctl "SimpleNotificationService/controller"
	"SimpleNotificationService/modules/converter"
	"SimpleNotificationService/modules/sns"
	util "SimpleNotificationService/utility"
	"SimpleNotificationService/utility/arn"
	"SimpleNotificationService/utility/response/render"
	"encoding/json"
	"encoding/xml"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// PublishInput ...
type PublishInput struct {
	TopicArn         string                  `form:"TopicArn" binding:"required"`
	Message          string                  `form:"Message" binding:"required"`
	MsgAttrs         []ctl.MsgAttributeEntry `sns:"MessageAttributes.entry" json:",omitempty"`
	Subject          string                  `form:"Subject"`
	MessageStructure string                  `form:"MessageStructure"`
}

// PublishOutput ...
type PublishOutput struct {
	XMLName          xml.Name             `xml:"PublishResponse"`
	Xmlns            string               `xml:"xmlns,attr"`
	PublishResult    PublishResult        `xml:"PublishResult"`
	ResponseMetadata ctl.ResponseMetadata `xml:"ResponseMetadata"`
}

type PublishResult struct {
	MessageId string `xml:"MessageId"`
}

func (p *PublishInput) MsgAttrsHandler(input []string) {
	p.MsgAttrs = append(p.MsgAttrs, ctl.MsgAttributeEntry{
		Name:        input[0],
		DataType:    input[1],
		StringValue: input[2],
	})
}

// Publish ...
func Publish(c *gin.Context) {
	zap.L().With(zap.String(cnt.Controller, "Publish"), zap.String(cnt.RequestID, c.GetString(cnt.RequestID))).Debug(cnt.ControllerWork)

	input := &PublishInput{}
	if err := c.ShouldBindWith(input, ctl.Custombinding); err != nil {
		zap.L().With(
			zap.String(cnt.Controller, "c.ShouldBindWith(...)"),
			zap.String(cnt.RequestID, c.GetString(cnt.RequestID)),
			zap.Any("input", input),
		).Error(err.Error())
		util.ErrorWithType(c, http.StatusBadRequest, util.SNSErrXMLFormat, &util.Error{
			Type:    "Sender",
			Code:    "MalformedInput",
			Message: err.Error(),
		})
		return
	}

	parseOutput, err := arn.ParseTopicArn(input.TopicArn)
	if err != nil {
		zap.L().With(
			zap.String(cnt.Controller, "sns.ParseTopicArn(...)"),
			zap.String(cnt.RequestID, c.GetString(cnt.RequestID)),
			zap.String("input", input.TopicArn),
		).Error(err.Error())
		util.ErrorWithType(c, http.StatusBadRequest, util.SNSErrXMLFormat, &util.Error{
			Type:    "Sender",
			Code:    "MalformedInput",
			Message: err.Error(),
		})
		return
	}

	// check the projectID same as certificate projectID
	if parseOutput.ProjectID != c.GetString(cnt.CtxProjectID) {
		zap.L().With(zap.String(cnt.Controller, "check ProjectID"), zap.String(cnt.RequestID, c.GetString(cnt.RequestID)), zap.String("parseOutput.ProjectID", parseOutput.ProjectID)).Error(cnt.ProjectNotFoundErr)
		util.ErrorWithType(c, http.StatusForbidden, util.SNSErrXMLFormat, &util.Error{
			Type:    "Sender",
			Code:    "Forbidden",
			Message: cnt.ProjectNotFoundErr,
		})
		return
	}

	msgAttrsMap, err := converter.ConvertMessageAttributes(input.MsgAttrs)
	if err != nil {
		zap.L().With(
			zap.String(cnt.Controller, "sns.ConvertMessageAttributes(...)"),
			zap.String(cnt.RequestID, c.GetString(cnt.RequestID)),
			zap.Any("message attributes", input.MsgAttrs),
		).Error(err.Error())
		util.ErrorWithType(c, http.StatusBadRequest, util.SNSErrXMLFormat, &util.Error{
			Type:    "Sender",
			Code:    "MalformedInput",
			Message: err.Error(),
		})
		return
	}
	msgAttrByte, err := json.Marshal(msgAttrsMap)
	if err != nil {
		zap.L().With(
			zap.String(cnt.Controller, "json.Marshal(...)"),
			zap.String(cnt.RequestID, c.GetString(cnt.RequestID)),
			zap.Any("message attributes map", msgAttrsMap),
		).Error(err.Error())
		util.ErrorWithType(c, http.StatusBadRequest, util.SNSErrXMLFormat, &util.Error{
			Type:    "Sender",
			Code:    "MalformedInput",
			Message: err.Error(),
		})
		return
	}

	modInput := &sns.PublishInput{
		InputBase: sns.InputBase{
			BaseInfo: sns.BaseInfo{
				ProjectID: parseOutput.ProjectID,
				UserID:    c.GetString(cnt.CtxUserID),
				RequestID: c.GetString(cnt.RequestID),
			},
		},
		TopicName:        parseOutput.TopicName,
		Message:          input.Message,
		MsgAttrsStr:      string(msgAttrByte),
		Subject:          input.Subject,
		MessageStructure: input.MessageStructure,
	}

	output, err := sns.Publish(modInput)
	if err != nil {
		zap.L().With(
			zap.String(cnt.Controller, "sns.Publish(...)"),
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

	render.XML(c, http.StatusOK, PublishOutput{
		Xmlns: cnt.AWSSNSDocsRef,
		PublishResult: PublishResult{
			MessageId: output.MessageId,
		},
		ResponseMetadata: ctl.ResponseMetadata{
			RequestID: c.GetString(cnt.RequestID),
		},
	})
}
