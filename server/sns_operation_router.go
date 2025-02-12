package server

import (
	cnt "SimpleNotificationService/constants"
	ctlResource "SimpleNotificationService/controller/resource"
	ctlSubscription "SimpleNotificationService/controller/subscription"
	ctlTopic "SimpleNotificationService/controller/topic"
	"fmt"
	"net/http"
	"net/url"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// 由於後端(Controller)後都是採用Query方法處理Request處理
// 把所有的POST or GET的參數重新轉換至Query裡面
func urlEncoded2Query(c *gin.Context) {
	maps := map[string]string{}
	c.ShouldBind(maps)
	query := url.Values{}
	for k, v := range maps {
		query.Set(k, v)
	}
	c.Request.URL.RawQuery = query.Encode()
}

func SNSOperations(c *gin.Context) {
	zap.L().Info(fmt.Sprintf("SNSOperations Action: %v", c.GetString(cnt.SNSOperationKey)))
	urlEncoded2Query(c)
	switch c.GetString(cnt.SNSOperationKey) {
	// Topic Operations
	case cnt.OpCreateTopic:
		ctlTopic.CreateTopic(c)
		return
	case cnt.OpDeleteTopic:
		ctlTopic.DeleteTopic(c)
		return
	case cnt.OpGetTopicAttributes:
		ctlTopic.GetTopicAttributes(c)
		return
	case cnt.OpSetTopicAttributes:
		ctlTopic.SetTopicAttributes(c)
		return
	case cnt.OpListTopics:
		ctlTopic.ListTopics(c)
		return

	// Subscription Operations
	case cnt.OpSubscribe:
		ctlSubscription.Subscribe(c)
		return
	case cnt.OpConfirmSubscription:
		ctlSubscription.ConfirmSubscription(c)
		return
	case cnt.OpListSubscriptions:
		ctlSubscription.ListSubscriptions(c)
		return
	case cnt.OpListSubscriptionsByTopic:
		ctlSubscription.ListSubscriptionsByTopic(c)
		return
	case cnt.OpSetSubscriptionAttributes:
		ctlSubscription.SetSubscriptionAttributes(c)
		return
	case cnt.OpGetSubscriptionAttributes:
		ctlSubscription.GetSubscriptionAttributes(c)
		return
	case cnt.OpUnsubscribe:
		ctlSubscription.Unsubscribe(c)
		return

	// Tag Operations & Others
	case cnt.OpTagResource:
		ctlResource.TagResource(c)
		return
	case cnt.OpUntagResource:
		ctlResource.UntagResource(c)
		return
	case cnt.OpListTagsForResource:
		ctlResource.ListTagsForResource(c)
		return
	case cnt.OpPublish:
		ctlResource.Publish(c)
		return
	case cnt.OpDownloadCertification:
		ctlResource.DownloadCertification(c)
		return
	case cnt.OpRetryConfirm:
		ctlResource.RetryConfirm(c)
		return
	default:
		// not implemented
		c.AbortWithStatus(http.StatusNotImplemented)
	}
}
