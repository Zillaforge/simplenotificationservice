// Package classification Simple Notification Service RESTful API.
//
// Simple Notification Service 以 Portal 需求列出其需要的 Restful API，Response 以 Json 格式呈現
//
//      Schemes: http
//      Host: 0.0.0.0:8092
//      Base path: /sns/api/v1
//      Version: 0.1.0
//
// swagger:meta
package main

import (
	"SimpleNotificationService/cmd"
	_ "SimpleNotificationService/configs"
)

func main() {
	cmd.Execute()
}
