package config

import (
	"strings"

	"github.com/rs/zerolog/log"
	"github.com/spf13/viper"
)

type Config struct {
	LogLevel string   `mapstructure:"loglevel"`
	Database Database `mapstructure:"database"`
	// Your Other Environment Variables
}

type Database struct {
	Host string `mapstructure:"host"`
}

func InitConfig(configFile string) *Config {
	v := viper.New()
	if configFile != "" {
		v.SetConfigFile(configFile)
	} else {
		v.AddConfigPath("./config")
		v.SetConfigName("config")
	}

	v.SetConfigType("yaml")

	conf := &Config{
		LogLevel: "INFO", // Default log level
	}

	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()

	if err := v.ReadInConfig(); err != nil {
		log.Err(err)
	}

	if err := v.Unmarshal(conf); err != nil {
		log.Err(err)
	}

	return conf
}
