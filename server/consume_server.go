package server

import (
	"SimpleNotificationService/authentication"
	cnt "SimpleNotificationService/constants"
	emailCtl "SimpleNotificationService/controller/consumer/email"
	emaildCtl "SimpleNotificationService/controller/consumer/emaildynamic"
	emailjCtl "SimpleNotificationService/controller/consumer/emailjson"
	httpCtl "SimpleNotificationService/controller/consumer/http"
	httpdCtl "SimpleNotificationService/controller/consumer/httpdynamic"
	httpsCtl "SimpleNotificationService/controller/consumer/https"
	httpsdCtl "SimpleNotificationService/controller/consumer/httpsdynamic"
	"SimpleNotificationService/logger"
	mqExec "SimpleNotificationService/modules/msgqueue/execution"
	mqOps "SimpleNotificationService/modules/msgqueue/operation"
	modSub "SimpleNotificationService/modules/subscription"
	"SimpleNotificationService/services"
	"SimpleNotificationService/storage"
	"SimpleNotificationService/utility/arn"

	"go.uber.org/zap"
	"github.com/Zillaforge/toolkits/mviper"
)

func StartConsumer() {
	initConsumeServer()
	setupConsumer()
	startConsumer()
	signAction()
	closeConsumeServices()
}

func setupConsumer() {
	mqExec.SetupConsumer()
}

func startConsumer() {
	queues, err := mqOps.GetShardingQueue()
	if err != nil {
		zap.L().With(zap.String("server", "mqOps.GetShardingQueue")).Error(err.Error())
		return
	}
	engine := consumerEngine()
	// start consumer
	for id, queue := range queues {
		go mqOps.Consume(id, queue.Name, engine)
	}
}

func initConsumeServer() {
	logger.Init("simple_notification_service_consumer.log")
	// init services
	if err := services.InitServices(); err != nil {
		panic(err)
	}
	authentication.New(mviper.GetString("authentication.service"))
	storage.New(mviper.GetString("storage.provider"))
	mqExec.Connect()
	modSub.SetDefaultSub(&emaildCtl.EmailDynamic{}, &emailjCtl.EmailJSON{}, &emailCtl.Email{}, &httpCtl.HTTP{}, &httpsCtl.HTTPS{}, &httpsdCtl.HTTPSDynamic{}, &httpdCtl.HTTPDynamic{})
	modSub.Init(mviper.GetStringSlice("subscription.supports"), mviper.Get("subscription.configurations"))
	arn.Init(
		mviper.GetString("simple_notification_service.arn.prefix"),
		mviper.GetString("simple_notification_service.arn.partition"),
		cnt.SNSServiceType,
		mviper.GetString("simple_notification_service.arn.region"))
}

func closeConsumeServices() {
	zap.L().Sync()
	storage.Exec().Close()
	mqExec.Close()
}
