package subscription

import (
	cnt "SimpleNotificationService/constants"
	ctl "SimpleNotificationService/controller"
	"SimpleNotificationService/modules/sns"
	util "SimpleNotificationService/utility"
	arn "SimpleNotificationService/utility/arn"
	"SimpleNotificationService/utility/response/render"
	"encoding/xml"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type (
	// ListSubscriptionsInput ...
	ListSubscriptionsInput struct {
		NextToken string `form:"NextToken"`
	}

	// ListSubscriptionsOutput ...
	ListSubscriptionsOutput struct {
		XMLName                 xml.Name `xml:"ListSubscriptionsResponse"`
		Xmlns                   string   `xml:"xmlns,attr"`
		ListSubscriptionsResult ListSubscriptionsResult
		ResponseMetadata        ctl.ResponseMetadata `xml:"ResponseMetadata"`
	}
	// ListSubscriptionsResult ...
	ListSubscriptionsResult struct {
		XMLName       xml.Name      `xml:"ListSubscriptionsResult"`
		Subscriptions Subscriptions `xml:"Subscriptions"`
		NextToken     string        `xml:"NextToken,omitempty"`
	}
)

// ListSubscriptions ...
func ListSubscriptions(c *gin.Context) {
	requestID := c.GetString(cnt.RequestID)
	zap.L().With(zap.String(cnt.Controller, "ListSubscriptions"), zap.String(cnt.RequestID, requestID)).Debug(cnt.ControllerWork)
	// binding the ListSubscriptionsInput
	input := &ListSubscriptionsInput{}
	if err := c.ShouldBindWith(input, ctl.Custombinding); err != nil {
		zap.L().With(zap.String(cnt.Controller, "c.ShouldBindWith"), zap.String(cnt.RequestID, requestID), zap.Any("ListSubscriptionsInput", input)).Error(err.Error())
		util.ErrorWithType(c, http.StatusBadRequest, util.SNSErrXMLFormat, &util.Error{
			Type:    "Sender",
			Code:    "MalformedInput",
			Message: err.Error(),
		})
		return
	}
	// verify NextToken
	if input.NextToken != "" {
		if ok, err := util.NTVerify(input.NextToken); !ok {
			zap.L().With(zap.String(cnt.Controller, "util.NTVerify"), zap.String(cnt.RequestID, requestID), zap.Any("NextToken", input.NextToken)).Error(err.Error())
			util.ErrorWithType(c, http.StatusBadRequest, util.SNSErrXMLFormat, &util.Error{
				Type:    "Sender",
				Code:    "InvalidParameter",
				Message: errors.New("Invalid parameter: NextToken").Error(),
			})
			return
		}
	}
	// setting BaseInfo
	inputBase := sns.InputBase{BaseInfo: sns.BaseInfo{ProjectID: c.GetString(cnt.CtxProjectID), UserID: c.GetString(cnt.CtxUserID), RequestID: requestID}}
	// call ListSubscriptions module
	listSubscriptionsInput := &sns.ListSubscriptionsInput{NextToken: input.NextToken, InputBase: inputBase}
	data, err := sns.ListSubscriptions(listSubscriptionsInput)
	if err != nil {
		zap.L().With(zap.String(cnt.Controller, "sns.ListSubscriptions"), zap.String(cnt.RequestID, requestID), zap.Any("listSubscriptionsInput", listSubscriptionsInput)).Error(err.Error())
		util.ErrorWithType(c, http.StatusInternalServerError, util.SNSErrXMLFormat, &util.Error{
			Type:    "Sender",
			Code:    "Internal Server Error",
			Message: err.Error(),
		})
		return
	}
	// setting response member
	ListSubscriptionsResult := ListSubscriptionsResult{}
	for _, d := range data.Member {
		m := Member{
			Endpoint:        d.Endpoint,
			Owner:           d.Creator,
			Protocol:        d.Protocol,
			SubscriptionArn: checkSubscriptionStatus(d),
			TopicArn:        arn.NewTopicArn(d.ProjectID, d.TopicName),
		}
		ListSubscriptionsResult.Subscriptions.Member = append(ListSubscriptionsResult.Subscriptions.Member, m)
	}
	// setting response next token
	ListSubscriptionsResult.NextToken = data.NextToken
	// generate response xml
	render.XML(c, http.StatusOK, &ListSubscriptionsOutput{
		XMLName:                 xml.Name{},
		Xmlns:                   cnt.AWSSNSDocsRef,
		ListSubscriptionsResult: ListSubscriptionsResult,
		ResponseMetadata:        ctl.ResponseMetadata{RequestID: requestID},
	})
}

// generate the subscription status
func checkSubscriptionStatus(d sns.TopicJoinSubscriptions) string {
	switch {
	case d.Deleted:
		return "Deleted"
	case d.Pending:
		return "PendingConfirmation"
	default:
		return arn.NewSubscriptionArn(arn.NewTopicArn(d.ProjectID, d.TopicName), d.SubscriptionID)
	}
}
