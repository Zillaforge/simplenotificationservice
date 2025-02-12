package consumer

import (
	cnt "SimpleNotificationService/constants"
	"SimpleNotificationService/modules/filterpolicy"
	"SimpleNotificationService/modules/msgqueue"
	msgOP "SimpleNotificationService/modules/msgqueue/operation"
	"SimpleNotificationService/storage/common"
	"encoding/json"
	"fmt"

	"go.uber.org/zap"
)

func FilterPolicyChecker(proto int) func(c *msgqueue.Context) (err error) {
	return func(c *msgqueue.Context) (err error) {
		zap.L().With(zap.String(cnt.MiddlewareConsumer, "FilterPolicyChecker"), zap.String(cnt.RequestID, c.Header.RequestID)).Debug(cnt.MiddlewareWork)

		// function work while message type is msgOP.NotificationType
		if c.Header.MessageType == msgOP.NotificationType {
			msgAttrsMap := make(map[string]interface{})
			sub, exist := c.Get(c.GetTarget())
			if !exist {
				zap.L().With(zap.String(cnt.MiddlewareConsumer, "c.Get(...)"), zap.String(cnt.RequestID, c.Header.RequestID), zap.Any("c.GetTarget()", c.GetTarget())).Error("subscription not found")
				return fmt.Errorf("subscription not found")
			}

			json.Unmarshal([]byte(c.Header.MsgAttrsStr), &msgAttrsMap)
			isValid, err := filterpolicy.Eval(sub.(*common.SubscriptionInfo).FilterPolicy.String(), msgAttrsMap)
			if err != nil {
				zap.L().With(zap.String(cnt.MiddlewareConsumer, "filterpolicy.Eval(...)"), zap.String(cnt.RequestID, c.Header.RequestID), zap.Any("policyStr", sub.(*common.SubscriptionInfo).FilterPolicy.String()), zap.Any("input", msgAttrsMap)).Error(err.Error())
				return err
			}
			if !isValid {
				zap.L().With(zap.String(cnt.MiddlewareConsumer, "filterpolicy.Eval(...)"), zap.String(cnt.RequestID, c.Header.RequestID), zap.Any("policyStr", sub.(*common.SubscriptionInfo).FilterPolicy.String()), zap.Any("input", msgAttrsMap)).Debug("message attributes not match")
				return fmt.Errorf("message attributes not match")
			}
		}
		return nil
	}
}
