package database

import (
	"SimpleNotificationService/storage"
	"fmt"

	"github.com/spf13/cobra"
	"pegasus-cloud.com/aes/toolkits/mviper"
)

// MigrateCmd ...
func MigrateCmd() (cmd *cobra.Command) {
	cmd = &cobra.Command{
		Use:   "migrate",
		Short: "Migrate to specific version",
		Long:  "Migrate to specific version",
		Run: func(cmd *cobra.Command, args []string) {
			if len(args) > 0 {
				version := args[0]
				storage.New(mviper.GetString("storage.provider"))
				if err := storage.Exec().Migrate(version); err != nil {
					panic(err)
				}
				fmt.Println(fmt.Sprintf("Database is migrated to version %s", version))
			} else {
				fmt.Println("You need to provide the version number which you want to migrate to ...")
			}
		},
	}
	return cmd
}
