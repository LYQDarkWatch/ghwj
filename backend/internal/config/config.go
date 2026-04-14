package config

import "os"

type Config struct {
	AppEnv      string
	AppPort     string
	StoreDriver string
	MySQLHost   string
	MySQLPort   string
	MySQLDB     string
	MySQLUser   string
	MySQLPass   string
	MySQLParams string
}

func Load() Config {
	return Config{
		AppEnv:      getenv("APP_ENV", "development"),
		AppPort:     getenv("APP_PORT", "8080"),
		StoreDriver: getenv("STORE_DRIVER", "memory"),
		MySQLHost:   getenv("MYSQL_HOST", "127.0.0.1"),
		MySQLPort:   getenv("MYSQL_PORT", "3306"),
		MySQLDB:     getenv("MYSQL_DB", "questionnaire"),
		MySQLUser:   getenv("MYSQL_USER", "questionnaire"),
		MySQLPass:   getenv("MYSQL_PASSWORD", "questionnaire"),
		MySQLParams: getenv("MYSQL_PARAMS", "charset=utf8mb4&parseTime=True&loc=Local"),
	}
}

func (cfg Config) MySQLDSN() string {
	return cfg.MySQLUser + ":" + cfg.MySQLPass +
		"@tcp(" + cfg.MySQLHost + ":" + cfg.MySQLPort + ")/" +
		cfg.MySQLDB + "?" + cfg.MySQLParams
}

func getenv(key string, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}

	return value
}
