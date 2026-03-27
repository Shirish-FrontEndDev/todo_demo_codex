package config

import (
	"fmt"
	"os"
	"strconv"
)

type Config struct {
	Env           string
	Port          string
	DBHost        string
	DBPort        string
	DBUser        string
	DBPassword    string
	DBServiceName string
	DBPoolMax     int
}

func Load() Config {
	cfg := Config{
		Env:           getEnv("APP_ENV", "development"),
		Port:          getEnv("SERVER_PORT", "8080"),
		DBHost:        getEnv("DB_HOST", "localhost"),
		DBPort:        getEnv("DB_PORT", "1521"),
		DBUser:        getEnv("DB_USER", "todo_app"),
		DBPassword:    getEnv("DB_PASSWORD", "todo_pass"),
		DBServiceName: getEnv("DB_SERVICE_NAME", "FREEPDB1"),
		DBPoolMax:     getEnvInt("DB_POOL_MAX", 10),
	}

	return cfg
}

func (c Config) OracleDSN() string {
	return fmt.Sprintf("oracle://%s:%s@%s:%s/%s",
		c.DBUser,
		c.DBPassword,
		c.DBHost,
		c.DBPort,
		c.DBServiceName,
	)
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	value := getEnv(key, "")
	if value == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}
	return parsed
}
