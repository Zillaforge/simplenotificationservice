package database

import (
	"SimpleNotificationService/storage"
	"fmt"

	"github.com/spf13/cobra"
	"go.uber.org/zap"
	"pegasus-cloud.com/aes/toolkits/mviper"
)

const syncMessage string = "Syncing %s database"

// SyncCmd ...
func SyncCmd() (cmd *cobra.Command) {
	return &cobra.Command{
		Use:   "sync",
		Short: "Create default databases",
		Long:  "Create default databases and views which be used in query",
		Run: func(cmd *cobra.Command, args []string) {
			provider := mviper.GetString("storage.provider")
			dbname := mviper.GetString(fmt.Sprintf("storage.%s.name", provider))
			zap.L().Info(fmt.Sprintf(syncMessage, dbname))
			storage.New(provider)
			if err := storage.Exec().Sync(); err != nil {
				fmt.Println(err)
			} else {
				fmt.Println("Sync database is successful !!")
			}
		},
	}
}
