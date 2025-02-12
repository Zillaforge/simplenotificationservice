package consumer

import (
	cnt "SimpleNotificationService/constants"
	"SimpleNotificationService/modules/msgqueue"
	modSub "SimpleNotificationService/modules/subscription"
	"SimpleNotificationService/storage"
	"SimpleNotificationService/storage/common"
	"SimpleNotificationService/utility"
	"errors"
	"fmt"

	"go.uber.org/zap"
)

func SubscriptionParser(c *msgqueue.Context) (err error) {
	zap.L().With(zap.String(cnt.MiddlewareConsumer, "SubscriptionParser"), zap.String(cnt.RequestID, c.Header.RequestID)).Debug(cnt.MiddlewareWork)

	topic, err := storage.Use().GetTopic(&common.GetTopicInput{ID: &c.Header.TopicID})
	if err != nil {
		zap.L().With(
			zap.String(cnt.ControllerConsumer, "storage.Use().GetTopic(...)"),
			zap.String(cnt.RequestID, c.Header.RequestID),
			zap.String(cnt.MessageID, c.Header.MessageID)).
			Error("get topic error: " + err.Error())
		return errors.New("get topic error")
	}
	// topic not found
	if topic == nil {
		errMessage := fmt.Errorf("topic not found: %s", c.Header.TopicID)
		zap.L().With(
			zap.String(cnt.ControllerConsumer, "storage.Use().GetTopic(...)"),
			zap.String(cnt.RequestID, c.Header.RequestID),
			zap.String(cnt.MessageID, c.Header.MessageID)).
			Error(errMessage.Error())
		return errMessage
	}
	c.Set(fmt.Sprintf(cnt.TopicTag, c.Header.TopicID), topic)
	var subs []common.SubscriptionInfo
	if c.Header.SubscriptionID != "" {
		// get subscriptions from database
		getSubscriptionInput := common.GetSubscriptionInput{
			ID: &c.Header.SubscriptionID,
		}
		res, err := storage.Use().GetSubscription(&getSubscriptionInput)
		if err != nil {
			zap.L().With(zap.String(cnt.MiddlewareConsumer, "storage.Use().GetSubscription"), zap.String(cnt.RequestID, c.Header.RequestID), zap.Any("input", getSubscriptionInput)).Error(err.Error())
			return err
		}
		if res == nil {
			zap.L().With(zap.String(cnt.MiddlewareConsumer, "storage.Use().GetSubscription"), zap.String(cnt.RequestID, c.Header.RequestID), zap.Any("input", getSubscriptionInput)).Error("subscription not found")
			return fmt.Errorf("subscription not found")
		}
		subs = []common.SubscriptionInfo{{
			ID:                 res.ID,
			TopicID:            res.TopicID,
			Protocol:           res.Protocol,
			Endpoint:           res.Endpoint,
			FilterPolicy:       res.FilterPolicy,
			DeliveryPolicy:     res.DeliveryPolicy,
			RedrivePolicy:      res.RedrivePolicy,
			RawMessageDelivery: res.RawMessageDelivery,
			Pending:            res.Pending,
			Deleted:            res.Deleted,
			Confirmed:          res.Confirmed,
			Creator:            res.Creator,
			CreatedAt:          res.CreatedAt,
			UpdatedAt:          res.UpdatedAt,
		}}
	} else {
		// list subscriptions from database
		listSubscriptionsInput := common.ListSubscriptionsInput{
			TopicID:   &c.Header.TopicID,
			Confirmed: utility.NewTrue(),
		}
		res, err := storage.Use().ListSubscriptions(&listSubscriptionsInput)
		if err != nil {
			zap.L().With(zap.String(cnt.MiddlewareConsumer, "storage.Use().ListSubscriptions"), zap.String(cnt.RequestID, c.Header.RequestID), zap.Any("input", listSubscriptionsInput)).Error(err.Error())
			return err
		}
		subs = res.Subscriptions
	}

	// add sub.ID: protocol to EndRouteMap and set subscription info to c.Set
	for _, sub := range subs {
		s := sub
		c.AddSubRoute(sub.ID, modSub.GetSubKey(sub.Protocol))
		c.Set(sub.ID, &s)
		// c.Set(cnt.CtxFilterPolicyWithEmail, sub.FilterPolicy)
	}

	return
}
