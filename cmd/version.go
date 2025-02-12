package cmd

import (
	cnt "SimpleNotificationService/constants"

	"fmt"

	"github.com/spf13/cobra"
)

//NewVersionCmd ...
func NewVersionCmd() (cmd *cobra.Command) {
	cmd = &cobra.Command{
		Use:   "version",
		Short: "Show Version",
		Long:  "Show SimpleNotificationService Version",
		Run: func(cmd *cobra.Command, args []string) {
			version()
		},
	}
	return
}

func version() {
	fmt.Printf("%s: v%s\n", cnt.Kind, cnt.Version)
}
