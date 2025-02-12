package server

import (
	"SimpleNotificationService/cmd/common"
	"SimpleNotificationService/configs"
	"SimpleNotificationService/constants"

	"github.com/spf13/cobra"
)

//NewServeCmd ...
func NewServerCmd() (cmd *cobra.Command) {
	serverYaml := &common.YamlConfig{
		YamlName:         constants.ServerConfigFileName,
		YamlAbsolutePath: "",
		Region:           configs.RegionServer,
	}

	cmd = &cobra.Command{
		Use: "server",
		PersistentPreRun: func(cmd *cobra.Command, args []string) {
			serverYaml.ReadConfiguration()
		},
		Run: func(cmd *cobra.Command, args []string) {
			cmd.Help()
		},
	}

	cmd.PersistentFlags().StringVarP(serverYaml.ConfigurationFile(), "config", "c", "", "config file (default is /etc/ASUS/simple-notification-service-server.yaml)")
	cmd.AddCommand(newServeCmd())
	return
}
