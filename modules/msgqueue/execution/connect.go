package execution

import (
	cnt "SimpleNotificationService/constants"

	"go.uber.org/zap"
	mq "pegasus-cloud.com/aes/pegasusmsgqueueclient/msgqueue"
	"pegasus-cloud.com/aes/pegasusmsgqueueclient/msgqueue/rabbitmq"
	"pegasus-cloud.com/aes/pegasusmsgqueueclient/msgqueue/rabbitmq/core"
	"pegasus-cloud.com/aes/toolkits/mviper"
)

var _handler mq.Handler

func Connect() {
	zap.L().With(zap.String("execution", "Connect")).Info("")
	_handler = mq.New(
		&rabbitmq.Provider{
			AMQP: core.AMQP{
				Kind:                   cnt.Kind,
				Account:                mviper.GetString("message_queue.account"),
				Password:               mviper.GetString("message_queue.password"),
				Host:                   mviper.GetString("message_queue.host"),
				ManageHost:             mviper.GetString("message_queue.manage_host"),
				Timeout:                mviper.GetInt("message_queue.timeout"),
				Vhost:                  mviper.GetString("message_queue.vhost"),
				OperationConnectionNum: mviper.GetInt("message_queue.operation_connection_num"),
				ConsumerConnectionNum:  mviper.GetInt("message_queue.consumer_connection_num"),
				ChannelNum:             mviper.GetInt("message_queue.channel_num"),
				ReplicaNum:             mviper.GetInt("message_queue.replica_num"),
				ShardingNum:            mviper.GetInt("message_queue.sharding_num"),

				ShardingQueueExchange: cnt.SNSExchangeName,
			},
		},
	)
}

func Close() {
	_handler.Close()
}

func MsgHandler() *mq.Handler {
	return &_handler
}
