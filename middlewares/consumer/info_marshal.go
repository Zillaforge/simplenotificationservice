package consumer

import (
	cnt "SimpleNotificationService/constants"
	"SimpleNotificationService/modules/msgqueue"
	mqOps "SimpleNotificationService/modules/msgqueue/operation"
	"encoding/json"

	"go.uber.org/zap"
)

func MessageMarshal(c *msgqueue.Context) error {
	zap.L().With(zap.String(cnt.MiddlewareConsumer, "MessageMarshal"), zap.String(cnt.RequestID, c.Header.RequestID)).Debug(cnt.MiddlewareWork)

	header := mqOps.SNSHeader{}

	b, err := json.Marshal(c.RawHeader)
	if err != nil {
		zap.L().With(zap.String(cnt.MiddlewareConsumer, "json.Marshal"), zap.String(cnt.RequestID, c.Header.RequestID), zap.Any("c.RawHeader", c.RawHeader)).Error(err.Error())
		return err
	}
	err = json.Unmarshal(b, &header)
	if err != nil {
		zap.L().With(zap.String(cnt.MiddlewareConsumer, "json.Unmarshal"), zap.String(cnt.RequestID, c.Header.RequestID), zap.Any("c.RawHeader", string(b))).Error(err.Error())
		return err
	}

	c.Header = header
	return nil
}
