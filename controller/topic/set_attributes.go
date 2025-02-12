package topic

import (
	cnt "SimpleNotificationService/constants"
	ctl "SimpleNotificationService/controller"
	dp "SimpleNotificationService/modules/deliverypolicy"
	"SimpleNotificationService/modules/sns"
	util "SimpleNotificationService/utility"
	"SimpleNotificationService/utility/arn"
	"SimpleNotificationService/utility/response/render"
	"encoding/json"
	"encoding/xml"
	"net/http"
	"net/url"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// SetTopicAttributesInput ...
type SetTopicAttributesInput struct {
	AttributeName  string `form:"AttributeName" binding:"required"`
	TopicArn       string `form:"TopicArn" binding:"required"`
	AttributeValue string `form:"AttributeValue"`
}

// SetTopicAttributesOutput ...
type SetTopicAttributesOutput struct {
	XMLName          xml.Name             `xml:"SetTopicAttributesResponse"`
	Xmlns            string               `xml:"xmlns,attr"`
	ResponseMetadata ctl.ResponseMetadata `xml:"ResponseMetadata"`
}

const (
	deliveryPolicy string = "DeliveryPolicy"
	policy         string = "Policy"
	displayName    string = "DisplayName"
	kmsMasterKeyId string = "KmsMasterKeyId"
)

// SetTopicAttributes ...
func SetTopicAttributes(c *gin.Context) {
	zap.L().With(
		zap.String(cnt.Controller, "SetTopicAttributes"),
		zap.String(cnt.RequestID, c.GetString(cnt.RequestID))).Debug(cnt.ControllerWork)

	input := &SetTopicAttributesInput{}
	if err := c.ShouldBindWith(input, ctl.Custombinding); err != nil {
		zap.L().With(
			zap.String(cnt.Controller, "c.ShouldBindWith(...)"),
			zap.String(cnt.RequestID, c.GetString(cnt.RequestID)),
			zap.Any("obj", input)).Error(err.Error())
		util.ErrorWithType(c, http.StatusBadRequest, util.SNSErrXMLFormat, &util.Error{
			Type:    "Sender",
			Code:    "InvalidParameter",
			Message: err.Error(),
		})
		return
	}

	arn, err := arn.ParseTopicArn(input.TopicArn)
	if err != nil {
		zap.L().With(
			zap.String(cnt.Controller, "arn.ParseTopicArn(...)"),
			zap.String(cnt.RequestID, c.GetString(cnt.RequestID)),
			zap.Any("topicArn", input.TopicArn),
		).Error(err.Error())
		util.ErrorWithType(c, http.StatusBadRequest, util.SNSErrXMLFormat, &util.Error{
			Type:    "Sender",
			Code:    "InvalidParameter",
			Message: err.Error(),
		})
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

	staInput := &sns.SetTopicAttributesInput{
		InputBase: sns.InputBase{
			BaseInfo: sns.BaseInfo{
				ProjectID: arn.ProjectID,
				UserID:    c.GetString(cnt.CtxUserID),
				RequestID: c.GetString(cnt.RequestID),
			},
		},
		TopicName: arn.TopicName,
	}

	attrValue, err := url.QueryUnescape(input.AttributeValue)
	if err != nil {
		zap.L().With(
			zap.String(cnt.Controller, "url.QueryUnescape(...)"),
			zap.String(cnt.RequestID, c.GetString(cnt.RequestID)),
			zap.Any("attribute value", input.AttributeValue)).Error(err.Error())
		util.ErrorWithType(c, http.StatusBadRequest, util.SNSErrXMLFormat, &util.Error{
			Type:    "Sender",
			Code:    "InvalidParameter",
			Message: err.Error(),
		})
		return
	}

	switch input.AttributeName {
	case deliveryPolicy:
		byteValue := []byte(attrValue)

		tdp := &dp.TopicDeliveryPolicy{}
		err := tdp.Valid(byteValue)
		if err != nil {
			zap.L().With(
				zap.String(cnt.Controller, "tdp.Valid(...)"),
				zap.String(cnt.RequestID, c.GetString(cnt.RequestID)),
				zap.Any(input.AttributeName, attrValue)).Error(err.Error())
			util.ErrorWithType(c, http.StatusBadRequest, util.SNSErrXMLFormat, &util.Error{
				Type:    "Sender",
				Code:    "InvalidParameter",
				Message: err.Error(),
			})
			return
		}

		staInput.AttributeName = input.AttributeName
		staInput.AttributeValue = byteValue
	case policy:
		// TODO: may validate contents in json
		byteValue := []byte(attrValue)
		valid := json.Valid(byteValue)
		if !valid {
			zap.L().With(
				zap.String(cnt.Controller, "json.Valid(...)"),
				zap.String(cnt.RequestID, c.GetString(cnt.RequestID)),
				zap.Any(input.AttributeName, attrValue)).Error(cnt.InvalidParameterErr)
			util.ErrorWithType(c, http.StatusBadRequest, util.SNSErrXMLFormat, &util.Error{
				Type:    "Sender",
				Code:    "InvalidParameter",
				Message: cnt.InvalidParameterErr,
			})
			return
		}

		staInput.AttributeName = input.AttributeName
		staInput.AttributeValue = byteValue
	case displayName:
		staInput.AttributeName = input.AttributeName
		staInput.AttributeValue = attrValue
	case kmsMasterKeyId:
		// TODO: Validate kmsMasterKeyId
		staInput.AttributeName = input.AttributeName
		staInput.AttributeValue = attrValue
	default:
		// Invalid attribute name
		zap.L().With(
			zap.String(cnt.Controller, "check attribute name"),
			zap.String(cnt.RequestID, c.GetString(cnt.RequestID)),
			zap.Any(input.AttributeName, attrValue)).Error(cnt.InvalidParameterErr)
		util.ErrorWithType(c, http.StatusBadRequest, util.SNSErrXMLFormat, &util.Error{
			Type:    "Sender",
			Code:    "InvalidParameter",
			Message: cnt.InvalidParameterErr,
		})
		return
	}

	err = sns.SetTopicAttributes(staInput)
	if err != nil {
		zap.L().With(
			zap.String(cnt.Controller, "sns.SetTopicAttributes(...)"),
			zap.String(cnt.RequestID, c.GetString(cnt.RequestID)),
			zap.Any("obj", staInput),
		).Error(err.Error())
		util.ErrorWithType(c, http.StatusInternalServerError, util.SNSErrXMLFormat, &util.Error{
			Type:    "Sender",
			Code:    "InternalError",
			Message: err.Error(),
		})
		return
	}

	render.XML(c, http.StatusOK, SetTopicAttributesOutput{
		Xmlns: cnt.AWSSNSDocsRef,
		ResponseMetadata: ctl.ResponseMetadata{
			RequestID: c.GetString(cnt.RequestID),
		},
	})
}
