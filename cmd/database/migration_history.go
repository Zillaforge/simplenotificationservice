package database

import (
	"SimpleNotificationService/storage"
	"fmt"

	"github.com/spf13/cobra"
	"pegasus-cloud.com/aes/toolkits/mviper"
)

// MigrationHistoryCMD ...
func MigrationHistoryCMD() (cmd *cobra.Command) {
	cmd = &cobra.Command{
		Use:   "migrationhistory",
		Short: "list the Database migration history",
		Long:  "list the Database migration history",
		Run: func(cmd *cobra.Command, args []string) {
			storage.New(mviper.GetString("storage.provider"))
			versions, err := storage.Exec().ListMigrationHistory()
			if err != nil {
				fmt.Println(err)
				return
			}
			if len(versions) == 0 {
				fmt.Println("There is no migration version in database")
				return
			}
			for _, version := range versions {
				fmt.Println(*version)
			}
		},
	}
	return cmd
}
