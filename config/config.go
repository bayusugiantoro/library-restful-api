package config

import (
	"github.com/spf13/viper"
	"go.uber.org/zap"
)

var AppConfig *viper.Viper

func LoadConfig(logger *zap.Logger) {
	AppConfig = viper.New()
	AppConfig.SetConfigName(".env")
	AppConfig.SetConfigType("env")
	AppConfig.AddConfigPath(".")
	
	AppConfig.AutomaticEnv()

	if err := AppConfig.ReadInConfig(); err != nil {
		logger.Warn("no .env file found, using environment variables", zap.Error(err))
	}

}

func SetupLogger() *zap.Logger {
	logger, _ := zap.NewProduction()
	return logger
} 