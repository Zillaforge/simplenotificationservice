package database

import (
	"SimpleNotificationService/cmd/common"
	"SimpleNotificationService/configs"
	"SimpleNotificationService/constants"

	"github.com/spf13/cobra"
)

// NewDatabaseCmd ...
func NewDatabaseCmd() (cmd *cobra.Command) {
	serverYaml := &common.YamlConfig{
		YamlName:         constants.ServerConfigFileName,
		YamlAbsolutePath: "",
		Region:           configs.RegionServer,
	}
	cmd = &cobra.Command{
		Use: "database",
		PersistentPreRun: func(cmd *cobra.Command, args []string) {
			serverYaml.ReadConfiguration()
		},
		Run: func(cmd *cobra.Command, args []string) {
			cmd.Help()
		},
	}
	cmd.PersistentFlags().StringVarP(serverYaml.ConfigurationFile(), "config", "c", "", "config file (default is /etc/ASUS/simple-notification-service-server.yaml)")
	cmd.AddCommand(SyncCmd(), MigrateCmd(), MigrationMapCMD(), MigrationHistoryCMD(), RollbackCmd())
	return cmd
}
