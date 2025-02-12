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
	"reflect"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// GetTopicAttributesInput ...
type GetTopicAttributesInput struct {
	TopicArn string `form:"TopicArn" binding:"required"`
}

// GetTopicAttributesOutput ...
type GetTopicAttributesOutput struct {
	XMLName                  xml.Name `xml:"GetTopicAttributesResponse"`
	Xmlns                    string   `xml:"xmlns,attr"`
	GetTopicAttributesResult GetTopicAttributesResult
	ResponseMetadata         ctl.ResponseMetadata `xml:"ResponseMetadata"`
}

type GetTopicAttributesResult struct {
	Attributes struct {
		XMLName xml.Name              `xml:"Attributes"`
		Entries []ctl.AttributeEntity `xml:"entry"`
	}
}

// GetTopicAttributes ...
func GetTopicAttributes(c *gin.Context) {
	input := &GetTopicAttributesInput{}
	requestID := c.GetString(cnt.RequestID)
	zap.L().With(zap.String(cnt.Controller, "GetTopicAttributes"), zap.Any("input", input), zap.String(cnt.RequestID, requestID)).Debug(cnt.ControllerWork)

	if err := c.ShouldBindWith(input, ctl.Custombinding); err != nil {
		zap.L().With(
			zap.String(cnt.Controller, "c.ShouldBindWith(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", input),
		).Error(err.Error())
		util.ErrorWithType(c, http.StatusBadRequest, util.SNSErrXMLFormat, &util.Error{
			Type:    "Sender",
			Code:    "InvalidParameter",
			Message: err.Error(),
		})
		return
	}

	// parse TopicArn
	arnResult, err := arn.ParseTopicArn(input.TopicArn)
	if err != nil {
		zap.L().With(zap.String("GetTopicAttributes", "sns.ParseTopicArn"), zap.String("TopicArn", input.TopicArn), zap.String(cnt.RequestID, requestID)).Error(err.Error())
		util.ErrorWithType(c, http.StatusBadRequest, util.SNSErrXMLFormat, &util.Error{
			Type:    "Sender",
			Code:    "Bad Request",
			Message: err.Error(),
		})
		return
	}

	// check the projectID same as certificate projectID
	if arnResult.ProjectID != c.GetString(cnt.CtxProjectID) {
		zap.L().With(zap.String(cnt.Controller, "check ProjectID"), zap.String(cnt.RequestID, c.GetString(cnt.RequestID)), zap.String("arnResult.ProjectID", arnResult.ProjectID)).Error(cnt.ProjectNotFoundErr)
		util.ErrorWithType(c, http.StatusBadRequest, util.SNSErrXMLFormat, &util.Error{
			Type:    "Sender",
			Code:    "Forbidden",
			Message: cnt.ProjectNotFoundErr,
		})
		return
	}

	// call sns module GetTopicAttributes
	getTopicAttributesInput := &sns.GetTopicAttributesInput{
		InputBase: sns.InputBase{
			BaseInfo: sns.BaseInfo{
				ProjectID: arnResult.ProjectID,
				RequestID: requestID,
			},
		},
		TopicName: arnResult.TopicName,
	}
	getTopicAttributesOutput, err := sns.GetTopicAttributes(getTopicAttributesInput)
	if err != nil {
		zap.L().With(zap.String("GetTopicAttributes", "sns.GetTopicAttributes"), zap.Any("getTopicAttributesInput", getTopicAttributesInput), zap.String(cnt.RequestID, requestID)).Error(err.Error())
		util.ErrorWithType(c, http.StatusInternalServerError, util.SNSErrXMLFormat, &util.Error{
			Type:    "Sender",
			Code:    "Internal Server Error",
			Message: err.Error(),
		})
		return
	}

	// init GetTopicAttributesResult
	result := &GetTopicAttributesResult{}

	// setting Attributes response
	valueReflect := reflect.ValueOf(&getTopicAttributesOutput.Attributes).Elem()

	for i := 0; i < valueReflect.NumField(); i++ {
		// 判斷是 pointer 或是 string
		switch valueReflect.Field(i).Kind() {
		case reflect.Ptr:
			if valueReflect.Field(i).Interface().(*string) != nil {
				result.Attributes.Entries = append(result.Attributes.Entries, ctl.AttributeEntity{
					Key:   valueReflect.Type().Field(i).Name,
					Value: *valueReflect.Field(i).Interface().(*string),
				})
			}
		case reflect.String:
			result.Attributes.Entries = append(result.Attributes.Entries, ctl.AttributeEntity{
				Key:   valueReflect.Type().Field(i).Name,
				Value: valueReflect.Field(i).Interface().(string),
			})
		}
	}

	output := &GetTopicAttributesOutput{
		Xmlns:                    cnt.AWSSNSDocsRef,
		GetTopicAttributesResult: *result,
		ResponseMetadata: ctl.ResponseMetadata{
			RequestID: requestID,
		},
	}

	render.XML(c, http.StatusOK, output)
}
