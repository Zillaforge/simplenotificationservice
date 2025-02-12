package topic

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

// DeleteTopicInput ...
type DeleteTopicInput struct {
	TopicArn string `form:"TopicArn" binding:"required"`
}

// DeleteTopicOutput ...
type DeleteTopicOutput struct {
	XMLName          xml.Name             `xml:"DeleteTopicResponse"`
	Xmlns            string               `xml:"xmlns,attr"`
	ResponseMetadata ctl.ResponseMetadata `xml:"ResponseMetadata"`
}

// DeleteTopic ...
func DeleteTopic(c *gin.Context) {
	zap.L().With(zap.String(cnt.Controller, "DeleteTopic"), zap.String(cnt.RequestID, c.GetString(cnt.RequestID))).Debug(cnt.ControllerWork)
	input := &DeleteTopicInput{}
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
	arn, err := arn.ParseTopicArn(input.TopicArn)
	if err != nil {
		zap.L().With(
			zap.String(cnt.Controller, "sns.ParseTopicArn(...)"),
			zap.String(cnt.RequestID, c.GetString(cnt.RequestID)),
			zap.Any("topicArn", input.TopicArn),
		).Error(err.Error())
		c.AbortWithStatus(http.StatusInternalServerError)
		return
	}

	// check the projectID same as certificate projectID
	if arn.ProjectID != c.GetString(cnt.CtxProjectID) {
		zap.L().With(zap.String(cnt.Controller, "check ProjectID"), zap.String(cnt.RequestID, c.GetString(cnt.RequestID)), zap.String("arn.ProjectID", arn.ProjectID)).Error(cnt.ProjectNotFoundErr)
		util.ErrorWithType(c, http.StatusBadRequest, util.SNSErrXMLFormat, &util.Error{
			Type:    "Sender",
			Code:    "Forbidden",
			Message: cnt.ProjectNotFoundErr,
		})
		return
	}

	deleteTopicInput := &sns.DeleteTopicInput{
		InputBase: sns.InputBase{
			BaseInfo: sns.BaseInfo{
				ProjectID: arn.ProjectID,
				UserID:    c.GetString(cnt.CtxUserID),
				RequestID: c.GetString(cnt.RequestID),
			},
		},
		TopicName: arn.TopicName,
	}
	if err = sns.DeleteTopic(deleteTopicInput); err != nil {
		zap.L().With(
			zap.String(cnt.Controller, "sns.DeleteTopic(...)"),
			zap.String(cnt.RequestID, c.GetString(cnt.RequestID)),
			zap.Any("input", deleteTopicInput),
		).Error(err.Error())
		c.AbortWithStatus(http.StatusInternalServerError)
		return
	}
	render.XML(c, http.StatusOK, &DeleteTopicOutput{
		Xmlns: cnt.AWSSNSDocsRef,
		ResponseMetadata: ctl.ResponseMetadata{
			RequestID: c.GetString(cnt.RequestID),
		},
	})
}
