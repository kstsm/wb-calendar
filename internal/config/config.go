package config

import (
	"github.com/spf13/viper"
)

// Config хранит конфигурацию всего приложения.
type Config struct {
	Server Server
}

// Server хранит конфигурацию HTTP-сервера.
type Server struct {
	Host string
	Port int
}

// GetConfig загружает конфигурацию из .env файла и возвращает объект Config.
func GetConfig() Config {
	viper.SetConfigFile(".env")

	err := viper.ReadInConfig()
	if err != nil {
		panic("Failed to read .env file: " + err.Error())
	}

	return Config{
		Server: Server{
			Host: viper.GetString("SRV_HOST"),
			Port: viper.GetInt("SRV_PORT"),
		},
	}
}
