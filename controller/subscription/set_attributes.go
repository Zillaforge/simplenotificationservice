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
	"strconv"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// SetSubscriptionAttributesInput ...
type SetSubscriptionAttributesInput struct {
	SubscriptionArn string `form:"SubscriptionArn" binding:"required"`
	AttributeName   string `form:"AttributeName" binding:"required"`
	AttributeValue  string `form:"AttributeValue"`
}

// SetSubscriptionAttributesOutput ...
type SetSubscriptionAttributesOutput struct {
	XMLName          xml.Name             `xml:"SetSubscriptionAttributesResponse"`
	Xmlns            string               `xml:"xmlns,attr"`
	ResponseMetadata ctl.ResponseMetadata `xml:"ResponseMetadata"`
}

// SetSubscriptionAttributes ...
func SetSubscriptionAttributes(c *gin.Context) {
	zap.L().With(zap.String(cnt.Controller, "SetSubscriptionAttributes"), zap.String(cnt.RequestID, c.GetString(cnt.RequestID))).Debug(cnt.ControllerWork)

	input := &SetSubscriptionAttributesInput{}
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

	// Parse SubscriptionArn from input
	subscriptionArn, err := arn.ParseSubscriptionArn(input.SubscriptionArn)
	if err != nil {
		zap.L().With(zap.String(cnt.Controller, "arn.ParseSubscriptionArn(...)"), zap.String(cnt.RequestID, c.GetString(cnt.RequestID)), zap.Any("subscriptionArn", input.SubscriptionArn)).Error(err.Error())
		util.ErrorWithType(c, http.StatusBadRequest, util.SNSErrXMLFormat, &util.Error{
			Type:    "Sender",
			Code:    "Bad Request",
			Message: err.Error(),
		})
		return
	}

	// check the projectID same as certificate projectID
	if subscriptionArn.ProjectID != c.GetString(cnt.CtxProjectID) {
		zap.L().With(zap.String(cnt.Controller, "check ProjectID"), zap.String(cnt.RequestID, c.GetString(cnt.RequestID)), zap.String("subscriptionArn.ProjectID", subscriptionArn.ProjectID)).Error(cnt.ProjectNotFoundErr)
		util.ErrorWithType(c, http.StatusBadRequest, util.SNSErrXMLFormat, &util.Error{
			Type:    "Sender",
			Code:    "Forbidden",
			Message: cnt.ProjectNotFoundErr,
		})
		return
	}

	// Create SetSubscriptionAttributesInput
	setSubscriptionAttributesInput := &sns.SetSubscriptionAttributesInput{
		InputBase: sns.InputBase{
			BaseInfo: sns.BaseInfo{
				ProjectID: subscriptionArn.ProjectID,
				UserID:    c.GetString(cnt.CtxUserID),
				RequestID: c.GetString(cnt.RequestID),
			},
		},
		SubscriptionID: subscriptionArn.SubscriptionID,
		TopicName:      subscriptionArn.TopicName,
		AttributeName:  input.AttributeName,
	}

	// TODO: use validator function to check input
	switch input.AttributeName {
	case "RawMessageDelivery":
		res, err := strconv.ParseBool(input.AttributeValue)
		if err != nil {
			zap.L().With(zap.String(cnt.Controller, "strconv.ParseBool((...)"), zap.String(input.AttributeValue, input.AttributeValue)).Error(err.Error())
			util.ErrorWithType(c, http.StatusBadRequest, util.SNSErrXMLFormat, &util.Error{
				Type:    "Sender",
				Code:    "Bad Request",
				Message: err.Error(),
			})
			return
		}
		setSubscriptionAttributesInput.AttributeValue = res
	default:
		setSubscriptionAttributesInput.AttributeValue = input.AttributeValue
	}

	// Call sns module SetSubscriptionAttributes
	err = sns.SetSubscriptionAttributes(setSubscriptionAttributesInput)

	if err != nil {
		zap.L().With(zap.String(cnt.Controller, "sns.SetSubscriptionAttributes(...)"),
			zap.String(cnt.RequestID, c.GetString(cnt.RequestID)),
			zap.Any("SetSubscriptionAttributes", setSubscriptionAttributesInput)).Error(err.Error())

		if err.Error() == "subscription is not exist" || err.Error() == "topic is not exist" {
			util.ErrorWithType(c, http.StatusNotFound, util.SNSErrXMLFormat, &util.Error{
				Type:    "Sender",
				Code:    "Not Found",
				Message: err.Error(),
			})
		} else {
			util.ErrorWithType(c, http.StatusInternalServerError, util.SNSErrXMLFormat, &util.Error{
				Type:    "Sender",
				Code:    "Internal Server Error",
				Message: err.Error(),
			})
		}
		return
	}

	render.XML(c, http.StatusOK, &SetSubscriptionAttributesOutput{
		Xmlns: cnt.AWSSNSDocsRef,
		ResponseMetadata: ctl.ResponseMetadata{
			RequestID: c.GetString(cnt.RequestID),
		},
	})
}
