package operation

import (
	cnt "SimpleNotificationService/constants"
	mqExec "SimpleNotificationService/modules/msgqueue/execution"
	"time"

	"go.uber.org/zap"
	"pegasus-cloud.com/aes/pegasusmsgqueueclient/msgqueue/common"
	"pegasus-cloud.com/aes/toolkits/mviper"
)

func (r *RMQCore) GetShardingQueue() (queues []*common.Queue, err error) {
	zap.L().With(zap.String("Modules.Msgqueue.Operation.RMQCore", "GetShardingQueue")).Debug(cnt.ModuleWork)

	var (
		retry int
	)

	// retry if the number of GetSharding() is less than config input
	for len(queues) < mviper.GetInt("message_queue.sharding_num") && retry < 10 {
		queues, err = mqExec.MsgHandler().Queue().GetSharding()
		if err != nil {
			zap.L().With(zap.String("Modules.Msgqueue.Operation.RMQCore", "mq.Queue().GetSharding()")).Error(err.Error())
			return
		}
		retry++
		time.Sleep(1 * time.Second)
	}

	return
}

func GetShardingQueue() (queues []*common.Queue, err error) {
	return globalRMQClient.GetShardingQueue()
}
