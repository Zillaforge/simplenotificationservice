package emailjson

import (
	cnt "SimpleNotificationService/constants"

	"go.uber.org/zap"
	"gopkg.in/yaml.v3"
)

func (m *EmailJSON) SetConfig(conf []byte) {
	if err := yaml.Unmarshal(conf, &m); err != nil {
		zap.L().With(
			zap.String(cnt.ControllerConsumer, "(m *EmailJSON) SetConfig(...)"),
			zap.String("Configuration", string(conf))).
			Warn(err.Error())
	}
}
