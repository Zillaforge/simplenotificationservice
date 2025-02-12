package subscription

import (
	cnt "SimpleNotificationService/constants"
	ctl "SimpleNotificationService/controller"
	"SimpleNotificationService/modules/converter"
	"SimpleNotificationService/modules/sns"
	sub "SimpleNotificationService/modules/subscription"
	util "SimpleNotificationService/utility"
	"SimpleNotificationService/utility/arn"
	"SimpleNotificationService/utility/response/render"
	"SimpleNotificationService/utility/validator"
	"encoding/xml"
	"fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// SubscribeInput ...
type SubscribeInput struct {
	Attrs    []ctl.AttributeEntity `sns:"Attributes.entry"`
	Endpoint string                `form:"Endpoint" binding:"required"`
	Protocol string                `form:"Protocol" binding:"required"`
	TopicArn string                `form:"TopicArn" binding:"required"`
}

// SubscribeOutput ...
type SubscribeOutput struct {
	XMLName          xml.Name             `xml:"SubscribeResponse"`
	Xmlns            string               `xml:"xmlns,attr"`
	SubscribeResult  SubscribeResult      `xml:"SubscribeResult"`
	ResponseMetadata ctl.ResponseMetadata `xml:"ResponseMetadata"`
}

type SubscribeResult struct {
	SubscriptionArn string `xml:"SubscriptionArn"`
}

// AttrsHandler ...
func (c *SubscribeInput) AttrsHandler(input []string) {
	c.Attrs = append(c.Attrs, ctl.AttributeEntity{
		Key:   input[0],
		Value: input[1],
	})
}

// Subscribe ...
func Subscribe(c *gin.Context) {
	zap.L().With(
		zap.String(cnt.Controller, "Subscribe"),
		zap.String(cnt.RequestID, c.GetString(cnt.RequestID)),
	).Debug(cnt.ControllerWork)

	input := &SubscribeInput{}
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
			zap.String(cnt.Controller, "sns.ParseSubscriptionArn(...)"),
			zap.String(cnt.RequestID, c.GetString(cnt.RequestID)),
			zap.Any("input", input.TopicArn),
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
		util.ErrorWithType(c, http.StatusBadRequest, util.SNSErrXMLFormat, &util.Error{
			Type:    "Sender",
			Code:    "Forbidden",
			Message: cnt.ProjectNotFoundErr,
		})
		return
	}

	subProv := sub.GetSubscribe(input.Protocol)
	if subProv == nil {
		zap.L().With(
			zap.String(cnt.Controller, "sub.GetSubscribe(...)"),
			zap.String(cnt.RequestID, c.GetString(cnt.RequestID)),
			zap.String("Protocol", input.Protocol),
		).Error("invalid protocol")
		util.ErrorWithType(c, http.StatusBadRequest, util.SNSErrXMLFormat, &util.Error{
			Type:    "Sender",
			Code:    "Bad Request",
			Message: "invalid protocol",
		})
		return
	}

	if _, err := subProv.CheckEndpoint(input.Endpoint); err != nil {
		zap.L().With(
			zap.String(cnt.Controller, "sub.GetSubscribe(...).CheckEndpoint(...)"),
			zap.String(cnt.RequestID, c.GetString(cnt.RequestID)),
			zap.String("endpoint", input.Endpoint),
		).Error(err.Error())
		util.ErrorWithType(c, http.StatusBadRequest, util.SNSErrXMLFormat, &util.Error{
			Type:    "Sender",
			Code:    "Bad Request",
			Message: err.Error(),
		})
		return
	}

	subscribeInput := &sns.SubscribeInput{
		InputBase: sns.InputBase{
			BaseInfo: sns.BaseInfo{
				ProjectID: parseOutput.ProjectID,
				UserID:    c.GetString(cnt.CtxUserID),
				RequestID: c.GetString(cnt.RequestID),
			},
		},
		TopicName: parseOutput.TopicName,
		Endpoint:  input.Endpoint,
		Protocol:  input.Protocol,
	}

	if err := converter.ConvertAttributes(input.Attrs, &subscribeInput.Attributes); err != nil {
		zap.L().With(
			zap.String(cnt.Controller, "sns.ConvertAttributes(...)"),
			zap.String(cnt.RequestID, c.GetString(cnt.RequestID)),
			zap.Any("a", input.Attrs),
			zap.Any("v", &subscribeInput.Attributes),
		).Error(err.Error())
		util.ErrorWithType(c, http.StatusBadRequest, util.SNSErrXMLFormat, &util.Error{
			Type:    "Sender",
			Code:    "Bad Request",
			Message: err.Error(),
		})
		return
	}

	if err = validator.Use().Struct(subscribeInput); err != nil {
		util.ErrorWithType(c, http.StatusBadRequest, util.SNSErrXMLFormat, &util.Error{
			Type:    "Sender",
			Code:    "InvalidParameter",
			Message: err.Error(),
		})
		return
	}

	if subscribeInput.Attributes.RawMessageDelivery != nil {
		convertRawMessageDelivery, err := strconv.ParseBool(*subscribeInput.Attributes.RawMessageDelivery)
		if err != nil {
			errMesage := "%s syntax Error"
			zap.L().With(
				zap.String(cnt.Controller, "strconv.ParseBool(...)"),
				zap.String(cnt.RequestID, c.GetString(cnt.RequestID)),
				zap.String("v", *subscribeInput.Attributes.RawMessageDelivery),
			).Error(fmt.Errorf(errMesage, *subscribeInput.Attributes.RawMessageDelivery).Error())
			util.ErrorWithType(c, http.StatusBadRequest, util.SNSErrXMLFormat, &util.Error{
				Type:    "Sender",
				Code:    "Bad Request",
				Message: fmt.Errorf(errMesage, *subscribeInput.Attributes.RawMessageDelivery).Error(),
			})
			return
		}

		if convertRawMessageDelivery {
			check := sub.GetSubscribe(input.Protocol).RawMessageDeliverySupported()
			if !check {
				errMesage := "%s protocol not support raw message delivery"
				zap.L().With(
					zap.String(cnt.Controller, "sub.GetSubscribe(...).RawMessageDeliverySupported(...)"),
					zap.String(cnt.RequestID, c.GetString(cnt.RequestID)),
					zap.Any("a", input),
					zap.Bool("RawMessageDeliverySupported", check),
				).Error(fmt.Errorf(errMesage, input.Protocol).Error())
				util.ErrorWithType(c, http.StatusBadRequest, util.SNSErrXMLFormat, &util.Error{
					Type:    "Sender",
					Code:    "Bad Request",
					Message: fmt.Errorf(errMesage, input.Protocol).Error(),
				})
				return
			}
		}
	}

	if _, err := sns.Subscribe(subscribeInput); err != nil {
		zap.L().With(
			zap.String(cnt.Controller, "sns.Subscribe(...)"),
			zap.String(cnt.RequestID, c.GetString(cnt.RequestID)),
			zap.Any("input", subscribeInput),
		).Error(err.Error())
		util.ErrorWithType(c, http.StatusInternalServerError, util.SNSErrXMLFormat, &util.Error{
			Type:    "Sender",
			Code:    "Internal Server Error",
			Message: err.Error(),
		})
		return
	}

	render.XML(c, http.StatusOK, &SubscribeOutput{
		Xmlns: cnt.AWSSNSDocsRef,
		SubscribeResult: SubscribeResult{
			SubscriptionArn: "pending confirmation",
		},
		ResponseMetadata: ctl.ResponseMetadata{
			RequestID: c.GetString(cnt.RequestID),
		},
	})
}
