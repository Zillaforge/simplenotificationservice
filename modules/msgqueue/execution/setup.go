package execution

import (
	cnt "SimpleNotificationService/constants"
	"fmt"

	"go.uber.org/zap"
	"pegasus-cloud.com/aes/pegasusmsgqueueclient/msgqueue/common"
	"pegasus-cloud.com/aes/pegasusmsgqueueclient/msgqueue/rabbitmq"
	"pegasus-cloud.com/aes/toolkits/mviper"
)

func SetupConsumer() {
	zap.L().With(zap.String("execution", "SetupConsumer")).Info("")

	// create ha policy
	if mviper.GetInt("message_queue.replica_num") > 0 {
		_handler.Queue().EnableHaMode("", rabbitmq.QueueType, mviper.GetInt("message_queue.replica_num"))
	}

	// create sharding exchange, policy
	if mviper.GetInt("message_queue.sharding_num") > 0 {
		// create sharding policy
		_handler.Queue().EnableShardingMode(fmt.Sprintf("^%s$", cnt.SNSExchangeName), rabbitmq.ExchangeType, mviper.GetInt("message_queue.sharding_num"))
		// create sharding exchange
		_handler.Queue().SetupRoutingMap(cnt.SNSExchangeName, "x-modulus-hash", nil)
		_handler.Queue().SetupRoutingMap(cnt.SNSDelayExchangeName, "x-delayed-message", []common.RoutingMap{{
			ExchangeName: cnt.SNSExchangeName,
		}}, common.Table{
			"x-delayed-type": "x-modulus-hash",
		})
	}
}
