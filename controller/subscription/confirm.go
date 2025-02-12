package subscription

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

// ConfirmSubscriptionInput ...
type ConfirmSubscriptionInput struct {
	AuthenticateOnUnsubscribe string `form:"AuthenticateOnUnsubscribe"`
	Token                     string `form:"Token" binding:"required"`
	TopicArn                  string `form:"TopicArn" binding:"required"`
}

// ConfirmSubscriptionOutput ...
type ConfirmSubscriptionOutput struct {
	XMLName                   xml.Name                  `xml:"ConfirmSubscriptionResponse"`
	Xmlns                     string                    `xml:"xmlns,attr"`
	ConfirmSubscriptionResult ConfirmSubscriptionResult `xml:"ConfirmSubscriptionResult"`
	ResponseMetadata          ctl.ResponseMetadata      `xml:"ResponseMetadata"`
}

type ConfirmSubscriptionResult struct {
	SubscriptionArn string `xml:"SubscriptionArn"`
}

// ConfirmSubscription ...
func ConfirmSubscription(c *gin.Context) {

	zap.L().With(
		zap.String(cnt.Controller, "ConfirmSubscription"),
		zap.String(cnt.RequestID, c.GetString(cnt.RequestID)),
	).Debug(cnt.ControllerWork)

	input := &ConfirmSubscriptionInput{}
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

	tokenInfo, err := util.GetSubscriptionID(input.Token)
	if err != nil {
		zap.L().With(
			zap.String(cnt.ModuleSubscription, "util.GetSubscriptionID(...)"),
			zap.String(cnt.RequestID, c.GetString(cnt.RequestID)),
			zap.String("input", input.Token),
		).Debug(cnt.ModuleWork)
		util.ErrorWithType(c, http.StatusBadRequest, util.SNSErrXMLFormat, &util.Error{
			Type:    "Sender",
			Code:    "MalformedInput",
			Message: err.Error(),
		})
		return
	}

	if parseOutput.ProjectID != tokenInfo.ProjectID {
		util.ErrorWithType(c, http.StatusBadRequest, util.SNSErrXMLFormat, &util.Error{
			Type:    "Sender",
			Code:    "MalformedInput",
			Message: "token and TopicArn not match",
		})
		return
	}

	confirmSubscriptionInput := &sns.ConfirmSubscriptionInput{
		InputBase: sns.InputBase{
			BaseInfo: sns.BaseInfo{
				ProjectID: tokenInfo.ProjectID,
				UserID:    c.GetString(cnt.CtxUserID),
			},
		},
		TopicName:   parseOutput.TopicName,
		TopicID:     tokenInfo.TopicID,
		SubscribeID: tokenInfo.SubscribeID,
	}

	confirmSubscriptionOutput, err := sns.ConfirmSubscription(confirmSubscriptionInput)
	if err != nil {
		zap.L().With(
			zap.String(cnt.Controller, "sns.ConfirmSubscription(...)"),
			zap.String(cnt.RequestID, c.GetString(cnt.RequestID)),
			zap.Any("input", confirmSubscriptionInput),
		).Error(err.Error())
		util.ErrorWithType(c, http.StatusInternalServerError, util.SNSErrXMLFormat, &util.Error{
			Type:    "Sender",
			Code:    "Internal Server Error",
			Message: err.Error(),
		})
		return
	}

	render.XML(c, http.StatusOK, &ConfirmSubscriptionOutput{
		Xmlns: cnt.AWSSNSDocsRef,
		ConfirmSubscriptionResult: ConfirmSubscriptionResult{
			SubscriptionArn: arn.NewSubscriptionArn(input.TopicArn, confirmSubscriptionOutput.SubscriptionID),
		},
		ResponseMetadata: ctl.ResponseMetadata{
			RequestID: c.GetString(cnt.RequestID),
		},
	})
}
