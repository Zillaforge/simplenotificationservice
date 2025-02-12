package consumer

import (
	cnt "SimpleNotificationService/constants"
	svc "SimpleNotificationService/server"
	"SimpleNotificationService/utility"
	"fmt"

	"github.com/spf13/cobra"
	"pegasus-cloud.com/aes/toolkits/mviper"
)

//NewServeCmd ...
func newServeCmd() (cmd *cobra.Command) {
	cmd = &cobra.Command{
		Use:   "serve",
		Short: "Start SimpleNotificationService Consumer",
		Long:  "Describe about starting SimpleNotificationService Consumer",
		Run: func(cmd *cobra.Command, args []string) {
			if utility.IsCVMatchWithSV(mviper.GetString("version"), cnt.Version) {
				svc.StartConsumer()
			} else {
				fmt.Println("The configuration is not the same version as system.")
			}
		},
	}
	return
}
