package operation

import (
	cnt "SimpleNotificationService/constants"
	mqExec "SimpleNotificationService/modules/msgqueue/execution"
	"fmt"
	"time"

	"go.uber.org/zap"
	"github.com/Zillaforge/pegasusmsgqueueclient/msgqueue/common"
)

func (r *RMQCore) Consume(id int, queueName string, msgsFunc func(common.Headers, common.Body) error) {
	zap.L().With(zap.String("Modules.Msgqueue.Operation.RMQCore", "Consume"), zap.Int(cnt.ConsumeID, id)).Debug(cnt.ModuleWork)
	for {
		if err := mqExec.MsgHandler().Queue().ConsumeWithFunc(queueName, false, msgsFunc); err != nil {
			zap.L().With(zap.String("Modules.Msgqueue.Operation.RMQCore", "mq.Queue().ConsumeWithFunc"), zap.Int(cnt.ConsumeID, id), zap.String("queueName", queueName)).Warn(fmt.Sprintf("consumer is closed: %v", err))
		}
		time.Sleep(5 * time.Second)
	}
}

func Consume(id int, queueName string, msgsFunc func(common.Headers, common.Body) error) {
	globalRMQClient.Consume(id, queueName, msgsFunc)
}
