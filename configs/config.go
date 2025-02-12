package configs

import (
	kitCfg "pegasus-cloud.com/aes/toolkits/configs"
	"pegasus-cloud.com/aes/toolkits/mviper"
)

const (
	//RegionServer 使用於Server
	RegionServer kitCfg.Region = -1
	//RegionConsumer 使用於RegionConsumer
	RegionConsumer kitCfg.Region = -2
)

func init() {
	mviper.SetDefault("version", "0.0.1", "-", kitCfg.LocalEnum, kitCfg.RegionGlobal)
	mviper.SetDefault("kind", "SimpleNotificationService", "-", kitCfg.LocalEnum, kitCfg.RegionGlobal)
	mviper.SetDefault("simple_notification_service.host", "", "-", kitCfg.RestartChangeEnum, kitCfg.RegionGlobal)
	mviper.SetDefault("simple_notification_service.scopes.request_timeout", 5, "-", kitCfg.RestartChangeEnum, kitCfg.RegionGlobal)

	//http attributes
	mviper.SetDefault("simple_notification_service.http_attributes.access_control_allow.origin", "*", "-", kitCfg.RestartChangeEnum, kitCfg.RegionGlobal)
	mviper.SetDefault("simple_notification_service.http_attributes.access_control_allow.credentials", "true", "-", kitCfg.RestartChangeEnum, kitCfg.RegionGlobal)
	mviper.SetDefault("simple_notification_service.http_attributes.access_control_allow.headers", "Origin, Content-Length, Content-Type, Authorization, Transparent-Project", "-", kitCfg.RestartChangeEnum, kitCfg.RegionGlobal)
	mviper.SetDefault("simple_notification_service.http_attributes.access_control_allow.methods", "GET, POST, PUT, PATCH, DELETE, HEAD", "-", kitCfg.RestartChangeEnum, kitCfg.RegionGlobal)
	mviper.SetDefault("simple_notification_service.http_attributes.access_control.expose_headers", "ETag, Request-ID, Version-ID", "-", kitCfg.RestartChangeEnum, RegionServer)

	//logger system
	mviper.SetDefault("simple_notification_service.logger.system_log.path", "log/", "-", kitCfg.RestartChangeEnum, kitCfg.RegionGlobal)
	mviper.SetDefault("simple_notification_service.logger.system_log.mode", "debug", "-", kitCfg.RestartChangeEnum, kitCfg.RegionGlobal)
	mviper.SetDefault("simple_notification_service.logger.system_log.max_size", 10, "-", kitCfg.RestartChangeEnum, kitCfg.RegionGlobal)
	mviper.SetDefault("simple_notification_service.logger.system_log.max_backups", 5, "-", kitCfg.RestartChangeEnum, kitCfg.RegionGlobal)
	mviper.SetDefault("simple_notification_service.logger.system_log.max_age", 10, "-", kitCfg.RestartChangeEnum, kitCfg.RegionGlobal)
	mviper.SetDefault("simple_notification_service.logger.system_log.compress", false, "-", kitCfg.RestartChangeEnum, kitCfg.RegionGlobal)
	mviper.SetDefault("simple_notification_service.logger.system_log.show_in_console", true, "-", kitCfg.RestartChangeEnum, kitCfg.RegionGlobal)

	//tls
	mviper.SetDefault("simple_notification_service.tls.enable", false, "-", kitCfg.RestartChangeEnum, kitCfg.RegionGlobal)
	mviper.SetDefault("simple_notification_service.tls.cert_path", "", "-", kitCfg.RestartChangeEnum, kitCfg.RegionGlobal)
	mviper.SetDefault("simple_notification_service.tls.key_path", "", "-", kitCfg.RestartChangeEnum, kitCfg.RegionGlobal)

	//Base Infos
	mviper.SetDefault("simple_notification_service.host_domain_name", "http://sns.api.pegasus.com", "-", kitCfg.RestartChangeEnum, RegionConsumer)

	// ARN
	mviper.SetDefault("simple_notification_service.arn.prefix", "arn", "-", kitCfg.RestartChangeEnum, kitCfg.RegionGlobal)
	mviper.SetDefault("simple_notification_service.arn.partition", "aws", "-", kitCfg.RestartChangeEnum, kitCfg.RegionGlobal)
	mviper.SetDefault("simple_notification_service.arn.region", "default", "-", kitCfg.RestartChangeEnum, kitCfg.RegionGlobal)

	// SNS Certificate
	mviper.SetDefault("simple_notification_service.sns_certificate.common_name", "", "-", kitCfg.RestartChangeEnum, kitCfg.RegionGlobal)
	mviper.SetDefault("simple_notification_service.sns_certificate.organization", "", "-", kitCfg.RestartChangeEnum, kitCfg.RegionGlobal)
	mviper.SetDefault("simple_notification_service.sns_certificate.country", "", "-", kitCfg.RestartChangeEnum, kitCfg.RegionGlobal)

	// transparent
	mviper.SetDefault("simple_notification_service.transparent.enable", true, "-", kitCfg.SysFactorEnum, kitCfg.RegionLocal)
	mviper.SetDefault("simple_notification_service.transparent.project", "14735dfa-5553-46cc-b4bd-405e711b223f", "-", kitCfg.SysFactorEnum, kitCfg.RegionLocal)

	// Message Queue Configuration
	mviper.SetDefault("message_queue.provider", "rabbitmq", "-", kitCfg.RestartChangeEnum, kitCfg.RegionGlobal)
	mviper.SetDefault("message_queue.account", "guest", "-", kitCfg.RestartChangeEnum, kitCfg.RegionGlobal)
	mviper.SetDefault("message_queue.password", "guest", "-", kitCfg.RestartChangeEnum, kitCfg.RegionGlobal)
	mviper.SetDefault("message_queue.host", "127.0.0.1:5672", "-", kitCfg.RestartChangeEnum, kitCfg.RegionGlobal)
	mviper.SetDefault("message_queue.manage_host", "127.0.0.1:15672", "-", kitCfg.RestartChangeEnum, kitCfg.RegionGlobal)
	mviper.SetDefault("message_queue.timeout", 10, "-", kitCfg.RestartChangeEnum, kitCfg.RegionGlobal)
	mviper.SetDefault("message_queue.vhost", "/", "-", kitCfg.RestartChangeEnum, kitCfg.RegionGlobal)
	mviper.SetDefault("message_queue.operation_connection_num", 2, "-", kitCfg.RestartChangeEnum, kitCfg.RegionGlobal)
	mviper.SetDefault("message_queue.consumer_connection_num", 1, "-", kitCfg.RestartChangeEnum, kitCfg.RegionGlobal)
	mviper.SetDefault("message_queue.channel_num", 2, "-", kitCfg.RestartChangeEnum, kitCfg.RegionGlobal)
	mviper.SetDefault("message_queue.replica_num", 0, "-", kitCfg.RestartChangeEnum, kitCfg.RegionGlobal)
	mviper.SetDefault("message_queue.sharding_num", 0, "-", kitCfg.RestartChangeEnum, kitCfg.RegionGlobal)

	// database
	mviper.SetDefault("storage.provider", "mariadb", "-", kitCfg.RestartChangeEnum, kitCfg.RegionGlobal)
	mviper.SetDefault("storage.auto_migrate", true, "-", kitCfg.RestartChangeEnum, kitCfg.RegionGlobal)
	mviper.SetDefault("storage.mariadb.ip", "127.0.0.1", "-", kitCfg.RestartChangeEnum, kitCfg.RegionGlobal)
	mviper.SetDefault("storage.mariadb.port", 3306, "-", kitCfg.RestartChangeEnum, kitCfg.RegionGlobal)
	mviper.SetDefault("storage.mariadb.account", "user", "-", kitCfg.RestartChangeEnum, kitCfg.RegionGlobal)
	mviper.SetDefault("storage.mariadb.password", "mypassword", "-", kitCfg.RestartChangeEnum, kitCfg.RegionGlobal)
	mviper.SetDefault("storage.mariadb.name", "sns", "-", kitCfg.RestartChangeEnum, kitCfg.RegionGlobal)
	mviper.SetDefault("storage.mariadb.timeout", 5, "-", kitCfg.RestartChangeEnum, kitCfg.RegionGlobal)
	mviper.SetDefault("storage.mariadb.max_open_conns", 150, "-", kitCfg.RestartChangeEnum, kitCfg.RegionGlobal)
	mviper.SetDefault("storage.mariadb.conn_max_lifetime", 10, "-", kitCfg.RestartChangeEnum, kitCfg.RegionGlobal)
	mviper.SetDefault("storage.mariadb.max_idle_conns", 150, "-", kitCfg.RestartChangeEnum, kitCfg.RegionGlobal)

	// Authentication
	mviper.SetDefault("authentication.service", "", "-", kitCfg.RestartChangeEnum, kitCfg.RegionGlobal)

	// Service
	mviper.SetDefault("services", []interface{}{}, "-", kitCfg.RestartChangeEnum, kitCfg.RegionGlobal)

	// Subscription
	mviper.SetDefault("subscription.supports", []string{}, "-", kitCfg.RestartChangeEnum, kitCfg.RegionGlobal)
	mviper.SetDefault("subscription.configurations", []map[string]interface{}{}, "-", kitCfg.RestartChangeEnum, RegionConsumer)
	mviper.SetDefault("subscription.constants.sender_mail", "pegasus@asus.com", "-", kitCfg.RestartChangeEnum, RegionConsumer)
	mviper.SetDefault("subscription.constants.sender_display_name", "Pegasus Notifications", "-", kitCfg.RestartChangeEnum, RegionConsumer)
	mviper.SetDefault("subscription.constants.publish_mail_subject", "Pegasus Notifications Message", "-", kitCfg.RestartChangeEnum, RegionConsumer)
	mviper.SetDefault("subscription.constants.confirm_mail_subject", "Pegasus Notification - Subscription Confirmation", "-", kitCfg.RestartChangeEnum, RegionConsumer)
	mviper.SetDefault("subscription.constants.opt_out_mail", "sns-opt-out@asus.com", "-", kitCfg.RestartChangeEnum, RegionConsumer)
	mviper.SetDefault("subscription.constants.support_url", "pegasus@asus.com", "-", kitCfg.RestartChangeEnum, RegionConsumer)

	// Policy
	mviper.SetDefault("policy.topic_delivery_policy", []byte(`{"http":{"defaultHealthyRetryPolicy":{"minDelayTarget":20,"maxDelayTarget":20,"numRetries":3,"numMaxDelayRetries":0,"numNoDelayRetries":0,"numMinDelayRetries":0,"backoffFunction":"linear"},"disableSubscriptionOverrides":false}}`), "-", kitCfg.RestartChangeEnum, kitCfg.RegionGlobal)
	mviper.SetDefault("policy.subscription_delivery_policy", []byte(`{"healthyRetryPolicy":{"minDelayTarget":20,"maxDelayTarget":20,"numRetries":3,"numMaxDelayRetries":0,"numNoDelayRetries":0,"numMinDelayRetries":0,"backoffFunction":"linear"},"throttlePolicy":null,"guaranteed":false}`), "-", kitCfg.RestartChangeEnum, kitCfg.RegionGlobal)
}
