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
	modSub "SimpleNotificationService/modules/subscription"
	"SimpleNotificationService/services"
	"SimpleNotificationService/storage"
	"SimpleNotificationService/utility/arn"
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go.uber.org/zap"
	"github.com/Zillaforge/toolkits/awsv4"
	"github.com/Zillaforge/toolkits/mviper"
)

var srvHTTP *http.Server

// Start ...
func Start() {
	initUpstreamServices()
	startHTTPServer()
	signAction()
	shutdownAllServer()
	closeUpstreamServices()
}

func startHTTPServer() {
	zap.L().Info("HTTP Server Started at " + mviper.GetString("simple_notification_service.host"))
	srvHTTP = &http.Server{
		Addr:    mviper.GetString("simple_notification_service.host"),
		Handler: router(),
	}
	if err := srvHTTP.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("listen: %s\n", err)
	}
}

func shutdownAllServer() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srvHTTP.Shutdown(ctx); err != nil {
		log.Fatal("HTTP Server forced to shutdown:", err)
		storage.Exec().Close()
	}
}

func initUpstreamServices() {
	logger.Init("simple_notification_service.log")
	// init services
	if err := services.InitServices(); err != nil {
		panic(err)
	}
	authentication.New(mviper.GetString("authentication.service"))
	awsv4.DefineServiceType(cnt.SNSServiceType)
	storage.New(mviper.GetString("storage.provider"))
	// migrate database to migrate map lastest version
	if mviper.GetBool("storage.auto_migrate") {
		if err := storage.Exec().AutoMigration(); err != nil {
			log.Fatal(err)
		}
	}

	mqExec.Connect()
	arn.Init(
		mviper.GetString("simple_notification_service.arn.prefix"),
		mviper.GetString("simple_notification_service.arn.partition"),
		cnt.SNSServiceType,
		mviper.GetString("simple_notification_service.arn.region"),
	)

	modSub.SetDefaultSub(&emaildCtl.EmailDynamic{}, &emailjCtl.EmailJSON{}, &emailCtl.Email{}, &httpCtl.HTTP{}, &httpsCtl.HTTPS{}, &httpsdCtl.HTTPSDynamic{}, &httpdCtl.HTTPDynamic{})
	modSub.InitSubscribeChecker(mviper.GetStringSlice("subscription.supports"))
}

func closeUpstreamServices() {
	zap.L().Sync()
	storage.Exec().Close()
	mqExec.Close()
}

func signAction() {
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM, syscall.SIGUSR2)
	for {
		sign := <-quit
		switch sign {
		case syscall.SIGINT, syscall.SIGTERM:
			zap.L().Info("Shutdown Service.")
			return
		case syscall.SIGUSR2:
			shutdownAllServer()
			closeUpstreamServices()
			initUpstreamServices()
			startHTTPServer()
		default:
			fmt.Println("Other Signal ", sign)
			return
		}
	}
}
