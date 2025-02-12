package topic

import (
	cnt "SimpleNotificationService/constants"
	ctl "SimpleNotificationService/controller"
	"SimpleNotificationService/modules/sns"
	"SimpleNotificationService/utility"
	util "SimpleNotificationService/utility"
	"SimpleNotificationService/utility/arn"
	"SimpleNotificationService/utility/response/render"
	"encoding/xml"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// ListTopicsInput ...
type ListTopicsInput struct {
	NextToken string `form:"NextToken"`
}

// ListTopicsOutput ...
type ListTopicsOutput struct {
	XMLName          xml.Name `xml:"ListTopicsResponse"`
	Xmlns            string   `xml:"xmlns,attr"`
	ListTopicsResult struct {
		XMLName   xml.Name `xml:"ListTopicsResult"`
		NextToken string   `xml:"NextToken,omitempty"`
		Topics    struct {
			XMLName xml.Name `xml:"Topics"`
			Members []Member
		}
	}
	ResponseMetadata ctl.ResponseMetadata `xml:"ResponseMetadata"`
}

type Member struct {
	XMLName  xml.Name `xml:"member"`
	TopicArn string   `xml:"TopicArn"`
}

// ListTopics ...
func ListTopics(c *gin.Context) {
	input := &ListTopicsInput{}
	requestID := c.GetString(cnt.RequestID)
	zap.L().With(zap.String(cnt.Controller, "ListTopics"), zap.Any("input", input), zap.String(cnt.RequestID, requestID)).Debug(cnt.ControllerWork)

	if err := c.ShouldBindWith(input, ctl.Custombinding); err != nil {
		zap.L().With(zap.String(cnt.Controller, "c.ShouldBindWith(...)"), zap.Any("input", input), zap.String(cnt.RequestID, requestID)).Error(err.Error())
		util.ErrorWithType(c, http.StatusBadRequest, util.SNSErrXMLFormat, &util.Error{
			Type:    "Sender",
			Code:    "MalformedInput",
			Message: err.Error(),
		})
		return
	}

	// verify NextToken
	if input.NextToken != "" {
		if ok, err := utility.NTVerify(input.NextToken); !ok {
			zap.L().With(zap.String(cnt.Controller, "utility.NTVerify(...)"), zap.String("NextToken", input.NextToken), zap.String(cnt.RequestID, requestID)).Error(err.Error())
			util.ErrorWithType(c, http.StatusBadRequest, util.SNSErrXMLFormat, &util.Error{
				Type:    "Sender",
				Code:    "InvalidParameter",
				Message: errors.New("Invalid parameter: NextToken").Error(),
			})
			return
		}
	}

	// call ListTopics sns module
	listTopicsInput := &sns.ListTopicsInput{
		InputBase: sns.InputBase{
			BaseInfo: sns.BaseInfo{
				ProjectID: c.GetString(cnt.CtxProjectID),
				RequestID: requestID,
			},
		},
		NextToken: input.NextToken,
	}
	results, err := sns.ListTopics(listTopicsInput)
	if err != nil {
		zap.L().With(zap.String(cnt.Controller, "sns.ListTopics(...)"), zap.Any("listTopicsInput", listTopicsInput), zap.String(cnt.RequestID, requestID)).Error(err.Error())
		util.ErrorWithType(c, http.StatusInternalServerError, util.SNSErrXMLFormat, &util.Error{
			Type:    "Sender",
			Code:    "Internal Server Error",
			Message: err.Error(),
		})
		return
	}

	// init output
	output := &ListTopicsOutput{
		Xmlns: cnt.AWSSNSDocsRef,
	}

	// setting response topic name
	for _, topicName := range results.TopicName {
		output.ListTopicsResult.Topics.Members = append(output.ListTopicsResult.Topics.Members,
			Member{TopicArn: arn.NewTopicArn(c.GetString(cnt.CtxProjectID), topicName)})
	}

	// setting response NextToken
	if results.NextToken != "" {
		output.ListTopicsResult.NextToken = results.NextToken
	}

	output.ResponseMetadata.RequestID = requestID
	render.XML(c, http.StatusOK, output)
}
