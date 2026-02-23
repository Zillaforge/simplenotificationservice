package common

import (
	"SimpleNotificationService/constants"
	"fmt"
	"os"
	"path/filepath"

	kitCfg "github.com/Zillaforge/toolkits/configs"
	"github.com/Zillaforge/toolkits/mviper"
)

type YamlConfig struct {
	YamlName         string
	YamlAbsolutePath string
	Region           kitCfg.Region
}

// ConfigurationFile ...
func (y *YamlConfig) ConfigurationFile() *string {
	return &y.YamlAbsolutePath
}

// ReadConfiguration ...
func (y *YamlConfig) ReadConfiguration() {
	configFolder := filepath.Join(constants.ConfigPath, y.YamlName)
	if y.YamlAbsolutePath != "" {
		configFolder = y.YamlAbsolutePath
	}
	if _, err := os.Stat(configFolder); os.IsNotExist(err) {
		fmt.Printf("Can't find yaml Configuration (%s): %v\n", configFolder, err)
		os.Exit(1)
	}

	v := mviper.New()
	v.SetConfigFile(configFolder)

	if err := v.ReadInConfig(); err != nil {
		fmt.Printf("Parser Consumer Configuration Failed : %v at: %s \n", err, configFolder)
		os.Exit(1)
	}

	if err := mviper.MergeConfigMap(v.AllSettings()); err != nil {
		fmt.Printf("Parser Consumer Configuration Failed : %v at: %s \n", err, configFolder)
		os.Exit(1)
	}
}
