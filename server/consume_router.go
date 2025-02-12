package server

import (
	midCon "SimpleNotificationService/middlewares/consumer"
	"SimpleNotificationService/modules/msgqueue"
	modSub "SimpleNotificationService/modules/subscription"

	"pegasus-cloud.com/aes/pegasusmsgqueueclient/msgqueue/common"
)

func consumerEngine() func(common.Headers, common.Body) error {
	engine := msgqueue.NewEngine()
	engine.Use(midCon.MessageMarshal)
	engine.Use(midCon.SubscriptionParser)
	modSub.LoadEndRoutes(func(i int, sp modSub.SubscriptionProvider) {
		engine.EndRoute(i, midCon.FilterPolicyChecker(i), sp.Notify)
	})

	return engine.Consume()
}
