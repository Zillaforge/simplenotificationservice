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

// UnsubscribeInput ...
type UnsubscribeInput struct {
	SubscriptionArn string `form:"SubscriptionArn" binding:"required"`
}

// UnsubscribeOutput ...
type UnsubscribeOutput struct {
	XMLName          xml.Name             `xml:"UnsubscribeResponse"`
	Xmlns            string               `xml:"xmlns,attr"`
	ResponseMetadata ctl.ResponseMetadata `xml:"ResponseMetadata"`
}

// Unsubscribe ...
func Unsubscribe(c *gin.Context) {
	zap.L().With(
		zap.String(cnt.Controller, "Unsubscribe"),
		zap.String(cnt.RequestID, c.GetString(cnt.RequestID)),
	).Debug(cnt.ControllerWork)
	input := &UnsubscribeInput{}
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

	arn, err := arn.ParseSubscriptionArn(input.SubscriptionArn)
	if err != nil {
		zap.L().With(
			zap.String(cnt.Controller, "sns.ParseSubscriptionArn(...)"),
			zap.String(cnt.RequestID, c.GetString(cnt.RequestID)),
			zap.Any("input", input.SubscriptionArn),
		).Error(err.Error())
		util.ErrorWithType(c, http.StatusBadRequest, util.SNSErrXMLFormat, &util.Error{
			Type:    "Sender",
			Code:    "MalformedInput",
			Message: err.Error(),
		})
		return
	}

	// check the projectID same as certificate projectID
	if c.GetString(cnt.CtxProjectID) != "anonymous" && arn.ProjectID != c.GetString(cnt.CtxProjectID) {
		zap.L().With(zap.String(cnt.Controller, "check ProjectID"), zap.String(cnt.RequestID, c.GetString(cnt.RequestID)), zap.String("arn.ProjectID", arn.ProjectID)).Error(cnt.ProjectNotFoundErr)
		util.ErrorWithType(c, http.StatusBadRequest, util.SNSErrXMLFormat, &util.Error{
			Type:    "Sender",
			Code:    "Forbidden",
			Message: cnt.ProjectNotFoundErr,
		})
		return
	}

	unsubscribeInput := &sns.UnsubscribeInput{
		InputBase: sns.InputBase{
			BaseInfo: sns.BaseInfo{
				ProjectID: arn.ProjectID,
				UserID:    c.GetString(cnt.CtxUserID),
				RequestID: c.GetString(cnt.RequestID),
			},
		},
		SubscriptionID: arn.SubscriptionID,
		TopicName:      arn.TopicName,
	}

	if err := sns.Unsubscribe(unsubscribeInput); err != nil {
		zap.L().With(
			zap.String(cnt.Controller, "sns.Unsubscribe(...)"),
			zap.String(cnt.RequestID, c.GetString(cnt.RequestID)),
			zap.Any("input", unsubscribeInput),
		).Error(err.Error())
		util.ErrorWithType(c, http.StatusInternalServerError, util.SNSErrXMLFormat, &util.Error{
			Type:    "Sender",
			Code:    "Internal Server Error",
			Message: err.Error(),
		})
		return
	}

	render.XML(c, http.StatusOK, UnsubscribeOutput{
		Xmlns: cnt.AWSSNSDocsRef,
		ResponseMetadata: ctl.ResponseMetadata{
			RequestID: c.GetString(cnt.RequestID),
		},
	})
}
