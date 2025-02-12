package subscription

import (
	cnt "SimpleNotificationService/constants"
	ctl "SimpleNotificationService/controller"
	"SimpleNotificationService/modules/sns"
	util "SimpleNotificationService/utility"
	"SimpleNotificationService/utility/arn"
	"SimpleNotificationService/utility/response/render"
	"encoding/xml"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// ListSubscriptionsByTopicInput ...
type ListSubscriptionsByTopicInput struct {
	NextToken string `form:"NextToken"`
	TopicArn  string `form:"TopicArn" binding:"required"`
}

// ListSubscriptionsByTopicOutput ...
type ListSubscriptionsByTopicOutput struct {
	XMLName                        xml.Name                       `xml:"ListSubscriptionsByTopicResponse"`
	Xmlns                          string                         `xml:"xmlns,attr"`
	ListSubscriptionsByTopicResult ListSubscriptionsByTopicResult `xml:"ListSubscriptionsByTopicResult"`
	ResponseMetadata               ctl.ResponseMetadata           `xml:"ResponseMetadata"`
}

// ListSubscriptionsByTopicResult ...
type ListSubscriptionsByTopicResult struct {
	Subscriptions Subscriptions `xml:"Subscriptions"`
	NextToken     string        `xml:"NextToken,omitempty"`
}

// Subscriptions ...
type Subscriptions struct {
	Member []Member
}

// ListSubscriptionsByTopic ...
func ListSubscriptionsByTopic(c *gin.Context) {
	requestID := c.GetString(cnt.RequestID)
	zap.L().With(zap.String(cnt.Controller, "ListSubscriptionsByTopic"), zap.String(cnt.RequestID, requestID)).Debug(cnt.ControllerWork)
	listSubscriptionsByTopicCtrInput := &ListSubscriptionsByTopicInput{}
	if err := c.ShouldBindWith(listSubscriptionsByTopicCtrInput, ctl.Custombinding); err != nil {
		zap.L().With(zap.String(cnt.Controller, "c.ShouldBindWith"), zap.String(cnt.RequestID, requestID), zap.Any("listSubscriptionsByTopicCtrInput", listSubscriptionsByTopicCtrInput)).Error(err.Error())
		util.ErrorWithType(c, http.StatusBadRequest, util.SNSErrXMLFormat, &util.Error{
			Type:    "Sender",
			Code:    "MalformedInput",
			Message: err.Error(),
		})
		return
	}
	// verify NextToken
	if listSubscriptionsByTopicCtrInput.NextToken != "" {
		if ok, err := util.NTVerify(listSubscriptionsByTopicCtrInput.NextToken); !ok {
			zap.L().With(zap.String(cnt.Controller, "util.NTVerify"), zap.String(cnt.RequestID, requestID), zap.Any("NextToken", listSubscriptionsByTopicCtrInput.NextToken)).Error(err.Error())
			util.ErrorWithType(c, http.StatusBadRequest, util.SNSErrXMLFormat, &util.Error{
				Type:    "Sender",
				Code:    "InvalidParameter",
				Message: errors.New("Invalid parameter: NextToken").Error(),
			})
			return
		}
	}
	// parse topic arn
	arnInfo, err := arn.ParseTopicArn(listSubscriptionsByTopicCtrInput.TopicArn)
	if err != nil {
		zap.L().With(zap.String(cnt.Controller, "sns.ParseTopicArn"), zap.String(cnt.RequestID, requestID), zap.Any("TopicArn", listSubscriptionsByTopicCtrInput.TopicArn)).Error(err.Error())
		util.ErrorWithType(c, http.StatusBadRequest, util.SNSErrXMLFormat, &util.Error{
			Type:    "Sender",
			Code:    "MalformedInput",
			Message: err.Error(),
		})
		return
	}

	// check the projectID same as certificate projectID
	if arnInfo.ProjectID != c.GetString(cnt.CtxProjectID) {
		zap.L().With(zap.String(cnt.Controller, "check ProjectID"), zap.String(cnt.RequestID, c.GetString(cnt.RequestID)), zap.String("arnInfo.ProjectID", arnInfo.ProjectID)).Error(cnt.ProjectNotFoundErr)
		util.ErrorWithType(c, http.StatusBadRequest, util.SNSErrXMLFormat, &util.Error{
			Type:    "Sender",
			Code:    "Forbidden",
			Message: cnt.ProjectNotFoundErr,
		})
		return
	}

	// settting BaseInfo
	inputbase := sns.InputBase{BaseInfo: sns.BaseInfo{ProjectID: c.GetString(cnt.CtxProjectID), UserID: c.GetString(cnt.CtxUserID), RequestID: requestID}}
	// call ListSubscriptionsByTopic module
	listSubscriptionsByTopicModInput := &sns.ListSubscriptionsByTopicInput{TopicName: arnInfo.TopicName, InputBase: inputbase, NextToken: listSubscriptionsByTopicCtrInput.NextToken}
	data, err := sns.ListSubscriptionsByTopic(listSubscriptionsByTopicModInput)
	if err != nil {
		zap.L().With(zap.String(cnt.Controller, "sns.ListSubscriptionsByTopic"), zap.String(cnt.RequestID, requestID), zap.Any("listSubscriptionsByTopicModInput", listSubscriptionsByTopicModInput)).Error(err.Error())
		util.ErrorWithType(c, http.StatusInternalServerError, util.SNSErrXMLFormat, &util.Error{
			Type:    "Sender",
			Code:    "Internal Server Error",
			Message: err.Error(),
		})
		return
	}
	// setting response member
	ListSubscriptionsByTopicResult := ListSubscriptionsByTopicResult{}
	for _, d := range data.Member {
		m := Member{
			Endpoint:        d.Endpoint,
			Owner:           d.Owner,
			Protocol:        d.Protocol,
			SubscriptionArn: arn.NewSubscriptionArn(arn.NewTopicArn(c.GetString(cnt.CtxProjectID), arnInfo.TopicName), d.SubscriptionID),
			TopicArn:        listSubscriptionsByTopicCtrInput.TopicArn,
		}
		ListSubscriptionsByTopicResult.Subscriptions.Member = append(ListSubscriptionsByTopicResult.Subscriptions.Member, m)
	}
	// setting nextToken
	ListSubscriptionsByTopicResult.NextToken = data.NextToken
	// generate xml output
	render.XML(c, http.StatusOK, &ListSubscriptionsByTopicOutput{
		XMLName:                        xml.Name{},
		Xmlns:                          cnt.AWSSNSDocsRef,
		ListSubscriptionsByTopicResult: ListSubscriptionsByTopicResult,
		ResponseMetadata:               ctl.ResponseMetadata{RequestID: requestID},
	})
}
