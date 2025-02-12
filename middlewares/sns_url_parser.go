package middlewares

import (
	cnt "SimpleNotificationService/constants"
	"SimpleNotificationService/modules/sns"
	"SimpleNotificationService/utility/arn"
	"bytes"
	"fmt"
	"io/ioutil"
	"strings"

	"github.com/gin-gonic/gin"
)

type ParserParams struct {
	Action                    string
	ReturnSubscriptionArn     string
	AuthenticateOnUnsubscribe string
	SubscriptionArn           string
}

func scanParams(c *gin.Context, v *ParserParams) {
	ByteBody, _ := ioutil.ReadAll(c.Request.Body)
	c.Request.Body = ioutil.NopCloser(bytes.NewBuffer(ByteBody))
	c.ShouldBind(v)
	c.Request.Body = ioutil.NopCloser(bytes.NewBuffer(ByteBody))
}

// SNSUrlParser ...
func SNSUrlParser(c *gin.Context) {
	c.Set(cnt.AuthorizationSkip, false)
	result := &ParserParams{}
	scanParams(c, result)
	action := result.Action
	match := cnt.OpDownloadCertificationPathRegex.FindStringSubmatch(c.Request.URL.Path)

	switch true {
	//一般樣式的RESTful API 也就是非SNS API
	case strings.HasPrefix(c.Request.URL.String(), fmt.Sprintf("%s%s", cnt.APIPrefix, cnt.APIVersion)):
		c.Set(cnt.AuthorizationSkip, true)
	case len(match) == 2:
		c.Set(cnt.SNSOperationKey, cnt.OpDownloadCertification)
		c.Set(cnt.AuthorizationSkip, true)
		c.Set(cnt.CtxSimpleNotificationServiceString, match[0])
		c.Set(cnt.CtxCertFilename, match[1])
		c.Set(cnt.CtxProjectID, "anonymous")
		c.Set(cnt.CtxUserID, "anonymous")

	//標準SNS API是使用 Action=Subscribe且在Query帶入ReturnSubscriptionArn=true時，才會對應到我們的RetryConfirm
	case action == cnt.OpSubscribe && strings.ToLower(result.ReturnSubscriptionArn) == "true":
		c.Set(cnt.SNSOperationKey, cnt.OpRetryConfirm)
	//ConfirmSubscription當在Query帶入AuthenticateOnUnsubscribe=false或不帶入則是無需驗證可直接進入Controller
	case action == cnt.OpConfirmSubscription && strings.ToLower(result.AuthenticateOnUnsubscribe) != "true":
		c.Set(cnt.SNSOperationKey, cnt.OpConfirmSubscription)
		c.Set(cnt.AuthorizationSkip, true)
		c.Set(cnt.CtxUserID, "anonymous")
		c.Set(cnt.CtxProjectID, "anonymous")
	case action == cnt.OpUnsubscribe && result.SubscriptionArn != "" && checkUnsubscribeWithUnauthenticate(result.SubscriptionArn):
		c.Set(cnt.SNSOperationKey, cnt.OpUnsubscribe)
		c.Set(cnt.AuthorizationSkip, true)
		c.Set(cnt.CtxUserID, "anonymous")
		c.Set(cnt.CtxProjectID, "anonymous")
	case action != "":
		c.Set(cnt.SNSOperationKey, action)

	}
}

func checkUnsubscribeWithUnauthenticate(subscribeArn string) bool {
	subArn, err := arn.ParseSubscriptionArn(subscribeArn)
	if err != nil {
		return false
	}
	input := &sns.GetSubscriptionAttributesInput{}
	input.BaseInfo.ProjectID = subArn.ProjectID
	input.SubscriptionID = subArn.SubscriptionID
	output, err := sns.GetSubscriptionAttributes(input)
	if err != nil {
		return false
	}

	return output.Attributes.ConfirmationWasAuthenticated == "false"
}
