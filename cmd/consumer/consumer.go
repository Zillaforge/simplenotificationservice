package consumer

import (
	"SimpleNotificationService/cmd/common"
	"SimpleNotificationService/configs"
	"SimpleNotificationService/constants"

	"github.com/spf13/cobra"
)

//NewServeCmd ...
func NewConsumerCmd() (cmd *cobra.Command) {
	consumerYaml := &common.YamlConfig{
		YamlName:         constants.ConsumerConfigFileName,
		YamlAbsolutePath: "",
		Region:           configs.RegionConsumer,
	}

	cmd = &cobra.Command{
		Use: "consumer",
		PersistentPreRun: func(cmd *cobra.Command, args []string) {
			consumerYaml.ReadConfiguration()
		},
		Run: func(cmd *cobra.Command, args []string) {
			cmd.Help()
		},
	}

	cmd.PersistentFlags().StringVarP(consumerYaml.ConfigurationFile(), "config", "c", "", "config file (default is /etc/ASUS/simple-notification-service-consumer.yaml)")
	cmd.AddCommand(newServeCmd())
	return
}
