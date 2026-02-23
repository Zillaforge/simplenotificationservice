package cmd

import (
	"SimpleNotificationService/cmd/consumer"
	"SimpleNotificationService/cmd/database"
	"SimpleNotificationService/cmd/server"

	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/Zillaforge/toolkits/mviper"
)

var (
	rootCmd = &cobra.Command{
		Use:   "SimpleNotificationService",
		Short: "SimpleNotificationService",
		Long:  "Describe about SimpleNotificationService",
	}
)

// Execute ...
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

func init() {
	cobra.OnInitialize(initConfig)
	rootCmd.AddCommand(NewVersionCmd(), consumer.NewConsumerCmd(), server.NewServerCmd(), database.NewDatabaseCmd())
}

func initConfig() {
	mviper.SetConfigType("yaml")
}
