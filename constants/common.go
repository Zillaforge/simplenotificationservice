package constants

const (
	Kind                   = "SimpleNotificationService"
	Version                = "0.4.1"
	APIPrefix              = "/sns/api/"
	APIVersion             = "v1"
	ConfigPath             = "/etc/ASUS"
	ConsumerConfigFileName = "simple-notification-service-consumer.yaml"
	ServerConfigFileName   = "simple-notification-service-server.yaml"

	MiddlewareWork = "Middleware work"
	ModuleWork     = "Module work"
	ControllerWork = "Controller work"
	StorageWork    = "Storage work"
	ConsumerWork   = "Consumer work"

	TopicTag = "Topic#%s"
	// ConsumeID ...
	ConsumeID = "Consume-ID"
	// RequestID ...
	RequestID = "Request-ID"
	// RequestID ...
	VersionID = "Version-ID"
	// MessageID
	MessageID = "Message-ID"
	// TopicID
	TopicID = "Topic-ID"
	// SubscriptionID
	SubscriptionID = "Subscription-ID"
	// AuthorizationSkip ...
	AuthorizationSkip = "AuthorizationSkip"
	// MessageQueue
	SNSExchangeName = "sns.sharding"
	// DelayExchange
	SNSDelayExchangeName = "sns.delaying"
	// Certificate ...
	CtxCertificate = "ctxCertificate"
	// CtxProjectID ...
	CtxProjectID = "ctxProjectID"
	// CtxUserID ...
	CtxUserID = "ctxUserID"
	//Context Set/Get
	CtxSimpleNotificationServiceString = "ctxSimpleNotificationServiceString"
	CtxCertFilename                    = "ctxCertFilename"
	// ModuleSNS  ...
	ModuleSNS = "Module.SNS"
	// ModuleSubscription  ...
	ModuleSubscription = "Module.Subscription"
	// ModuleS3  ...
	ModuleS3 = "Module.S3"
	// Storage ...
	Storage = "Storage"
	// ControllerConsumer
	ControllerConsumer = "Controller.Consumer"
	// Controller ...
	Controller = "Controller"
	// Middleware
	Middleware = "Middleware"
	// MiddlewareConsumer
	MiddlewareConsumer = "Middlewares.Consumer"
	// Transparent Project
	TransparentProject = "Transparent-Project"
)
