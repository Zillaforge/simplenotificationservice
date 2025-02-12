package database

import (
	"SimpleNotificationService/storage"
	"fmt"

	"github.com/spf13/cobra"
	"pegasus-cloud.com/aes/toolkits/mviper"
)

// RollbackCmd ...
func RollbackCmd() (cmd *cobra.Command) {
	cmd = &cobra.Command{
		Use:   "rollback",
		Short: "Rollback to the specific version",
		Long:  "Rollback to the specific version",
		Run: func(cmd *cobra.Command, args []string) {
			storage.New(mviper.GetString("storage.provider"))
			if err := storage.Exec().Rollback(); err != nil {
				fmt.Println(err)
				return
			}
			fmt.Println("Database rollback success")
		},
	}
	return cmd
}
