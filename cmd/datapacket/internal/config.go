package internal

import (
	"os"
	"path/filepath"

	"github.com/spf13/viper"
)

func initConfig() error {
	if cfgFile != "" {
		viper.SetConfigFile(cfgFile)
	} else {
		home, err := os.UserHomeDir()
		if err != nil {
			return err
		}
		viper.AddConfigPath(home)
		viper.SetConfigName(".datapacket")
		viper.SetConfigType("yaml")
	}

	viper.SetEnvPrefix("DATAPACKET")
	viper.AutomaticEnv()

	// Environment variable mappings
	viper.BindEnv("api_key", "DATAPACKET_API_KEY")
	viper.BindEnv("endpoint", "DATAPACKET_ENDPOINT")

	// Read config file (ignore if not found)
	viper.ReadInConfig()

	return nil
}

func getAPIKey() string {
	if apiKey != "" {
		return apiKey
	}
	return viper.GetString("api_key")
}

func getEndpoint() string {
	if endpoint != "" {
		return endpoint
	}
	return viper.GetString("endpoint")
}

func getOutput() string {
	if output != "" {
		return output
	}
	if v := viper.GetString("output"); v != "" {
		return v
	}
	return "table"
}

func getNoHeaders() bool {
	if noHeaders {
		return true
	}
	return viper.GetBool("no_headers")
}

func configFilePath() string {
	if cfgFile != "" {
		return cfgFile
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".datapacket.yaml")
}
