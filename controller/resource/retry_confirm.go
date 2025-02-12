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

// RetryConfirmInput ...
// Ensure ReturnSubscriptionArn is "true" with Action "Subscribe"
type RetryConfirmInput struct {
	Endpoint string `form:"Endpoint" binding:"required"`
	Protocol string `form:"Protocol" binding:"required"`
	TopicArn string `form:"TopicArn" binding:"required"`
}

// RetryConfirmOutput ...
type RetryConfirmOutput struct {
	XMLName          xml.Name             `xml:"SubscribeResponse"`
	Xmlns            string               `xml:"xmlns,attr"`
	SubscribeResult  SubscribeResult      `xml:"SubscribeResult"`
	ResponseMetadata ctl.ResponseMetadata `xml:"ResponseMetadata"`
}

// SubscribeResult ...
type SubscribeResult struct {
	SubscriptionArn string `xml:"SubscriptionArn"`
}

// RetryConfirm ...
func RetryConfirm(c *gin.Context) {
	requestID := c.GetString(cnt.RequestID)
	zap.L().With(zap.String(cnt.Controller, "RetryConfirm"), zap.String(cnt.RequestID, requestID)).Debug(cnt.ControllerWork)

	retryConfirmInput := &RetryConfirmInput{}
	if err := c.ShouldBindWith(retryConfirmInput, ctl.Custombinding); err != nil {
		util.ErrorWithType(c, http.StatusBadRequest, util.SNSErrXMLFormat, &util.Error{
			Type:    "Sender",
			Code:    "MalformedInput",
			Message: err.Error(),
		})
		return
	}

	// parse topic arn
	arnInfo, err := arn.ParseTopicArn(retryConfirmInput.TopicArn)
	if err != nil {
		zap.L().With(zap.String(cnt.Controller, "sns.ParseTopicArn"), zap.String(cnt.RequestID, requestID), zap.Any("TopicArn", retryConfirmInput.TopicArn)).Error(err.Error())
		util.ErrorWithType(c, http.StatusBadRequest, util.SNSErrXMLFormat, &util.Error{
			Type:    "Sender",
			Code:    "MalformedInput",
			Message: err.Error(),
		})
		return
	}

	// check the projectID same as certificate projectID
	if arnInfo.ProjectID != c.GetString(cnt.CtxProjectID) {
		zap.L().With(zap.String(cnt.Controller, "check ProjectID"), zap.String(cnt.RequestID, requestID), zap.String("arnInfo.ProjectID", arnInfo.ProjectID)).Error(cnt.ProjectNotFoundErr)
		util.ErrorWithType(c, http.StatusBadRequest, util.SNSErrXMLFormat, &util.Error{
			Type:    "Sender",
			Code:    "Forbidden",
			Message: cnt.ProjectNotFoundErr,
		})
		return
	}

	// call retry confirm module
	// settting BaseInfo
	inputbase := sns.InputBase{BaseInfo: sns.BaseInfo{ProjectID: arnInfo.ProjectID, UserID: c.GetString(cnt.CtxUserID), RequestID: requestID}}
	// call ListSubscriptionsByTopic module
	retryConfirmModInput := &sns.RetryConfirmInput{InputBase: inputbase, TopicName: arnInfo.TopicName, Endpoint: retryConfirmInput.Endpoint, Protocol: retryConfirmInput.Protocol}
	retryConfirmModOutput, err := sns.RetryConfirm(retryConfirmModInput)
	if err != nil {
		zap.L().With(zap.String(cnt.Controller, "sns.RetryConfirm"), zap.String(cnt.RequestID, requestID), zap.Any("retryConfirmModInput", retryConfirmModInput)).Error(err.Error())
		util.ErrorWithType(c, http.StatusInternalServerError, util.SNSErrXMLFormat, &util.Error{
			Type:    "Sender",
			Code:    "Internal Server Error",
			Message: err.Error(),
		})
		return
	}

	render.XML(c, http.StatusOK, &RetryConfirmOutput{
		Xmlns: cnt.AWSSNSDocsRef,
		SubscribeResult: SubscribeResult{
			// generate subscription arn
			SubscriptionArn: arn.NewSubscriptionArn(arn.NewTopicArn(c.GetString(cnt.CtxProjectID), arnInfo.TopicName), retryConfirmModOutput.SubscriptionID),
		},
		ResponseMetadata: ctl.ResponseMetadata{
			RequestID: requestID,
		},
	})
}
