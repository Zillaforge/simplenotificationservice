package subscription

import (
	cnt "SimpleNotificationService/constants"
	ctl "SimpleNotificationService/controller"
	"SimpleNotificationService/modules/sns"
	util "SimpleNotificationService/utility"
	"SimpleNotificationService/utility/arn"
	"SimpleNotificationService/utility/response/render"
	"fmt"
	"net/http"
	"reflect"

	"encoding/xml"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// GetSubscriptionAttributesInput ...
type GetSubscriptionAttributesInput struct {
	SubscriptionArn string `form:"SubscriptionArn" binding:"required"`
}

// GetSubscriptionAttributesOutput ...
type GetSubscriptionAttributesOutput struct {
	XMLName                         xml.Name                        `xml:"GetSubscriptionAttributesResponse"`
	Xmlns                           string                          `xml:"xmlns,attr"`
	GetSubscriptionAttributesResult GetSubscriptionAttributesResult `xml:"GetSubscriptionAttributesResult"`
	ResponseMetadata                ctl.ResponseMetadata            `xml:"ResponseMetadata"`
}

type GetSubscriptionAttributesResult struct {
	Attributes Attributes `xml:"Attributes"`
}

type Attributes struct {
	Entry []ctl.AttributeEntity `xml:"entry"`
}

// GetSubscriptionAttributes ...
func GetSubscriptionAttributes(c *gin.Context) {
	zap.L().With(zap.String(cnt.Controller, "GetSubscriptionAttributes"), zap.String(cnt.RequestID, c.GetString(cnt.RequestID))).Debug(cnt.ControllerWork)

	input := &GetSubscriptionAttributesInput{}
	if err := c.ShouldBindWith(input, ctl.Custombinding); err != nil {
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
		zap.L().With(zap.String(cnt.Controller, "sns.ParseSubscriptionArn(...)"), zap.String(cnt.RequestID, c.GetString(cnt.RequestID)), zap.Any("subscriptionArn", input.SubscriptionArn)).Error(err.Error())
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

	// Create GetSubscriptionAttributesInput
	getSubscriptionAttributesInput := &sns.GetSubscriptionAttributesInput{
		InputBase: sns.InputBase{
			BaseInfo: sns.BaseInfo{
				ProjectID: subscriptionArn.ProjectID,
				UserID:    c.GetString(cnt.CtxUserID),
				RequestID: c.GetString(cnt.RequestID),
			},
		},
		SubscriptionID: subscriptionArn.SubscriptionID,
	}

	// Call sns module GetSubscriptionAttributes
	subscriptionAttributes, err := sns.GetSubscriptionAttributes(getSubscriptionAttributesInput)
	if err != nil {
		zap.L().With(zap.String(cnt.Controller, "sns.GetSubscriptionAttributes(...)"), zap.String(cnt.RequestID, c.GetString(cnt.RequestID)), zap.Any("GetSubscriptionAttributesInput", getSubscriptionAttributesInput)).Error(err.Error())
		if err.Error() == "subscription does not exist" {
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
	// check the input topicName = output topicName
	// P.S. aws does not check topicName of SubscriptionArn
	if subscriptionArn.TopicName != subscriptionAttributes.Attributes.TopicName {
		util.ErrorWithType(c, http.StatusBadRequest, util.SNSErrXMLFormat, &util.Error{
			Type: "Sender",
			Code: "InvalidParameter",
			Message: fmt.Sprintf(
				"topicName(%s) of input SubscriptionArn is not the same as topicName(%s) of output",
				subscriptionArn.TopicName,
				subscriptionAttributes.Attributes.TopicName),
		})
		return
	}

	// Set AttributeEntity from GetSubscriptionAttributesOutput
	entry := []ctl.AttributeEntity{}

	// setting Attributes response
	valueReflect := reflect.ValueOf(&subscriptionAttributes.Attributes).Elem()

	for i := 0; i < valueReflect.NumField(); i++ {
		key := valueReflect.Type().Field(i).Name
		value := valueReflect.Field(i).Interface().(string)
		if key == "TopicName" {
			key = "TopicArn"
			value = arn.NewTopicArn(c.GetString(cnt.CtxProjectID), subscriptionArn.TopicName)
		} else if key == "SubscriptionID" {
			key = "SubscriptionArn"
			value = input.SubscriptionArn
		}
		if value != "{}" {
			entry = append(entry, ctl.AttributeEntity{
				Key:   key,
				Value: value,
			})
		}
	}

	render.XML(c, http.StatusOK, &GetSubscriptionAttributesOutput{
		Xmlns: cnt.AWSSNSDocsRef,
		GetSubscriptionAttributesResult: GetSubscriptionAttributesResult{
			Attributes: Attributes{
				Entry: entry,
			},
		},
		ResponseMetadata: ctl.ResponseMetadata{
			RequestID: c.GetString(cnt.RequestID),
		},
	})
}
