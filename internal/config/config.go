package config

import (
	"fmt"
	"os"
	"strconv"
)

type Config struct {
	Port           int
	MySQLHost      string
	MySQLPort      string
	MySQLUser      string
	MySQLPassword  string
	MySQLDatabase  string
}

func Load() (Config, error) {
	cfg := Config{
		MySQLHost:     getenvDefault("MYSQL_HOST", "127.0.0.1"),
		MySQLPort:     getenvDefault("MYSQL_PORT", "3306"),
		MySQLUser:     getenvDefault("MYSQL_USER", "root"),
		MySQLPassword: os.Getenv("MYSQL_PASSWORD"),
		MySQLDatabase: getenvDefault("MYSQL_DATABASE", "auto_shop_finder"),
	}
	portStr := os.Getenv("PORT")
	if portStr == "" {
		cfg.Port = 3000
	} else {
		p, err := strconv.Atoi(portStr)
		if err != nil {
			return Config{}, fmt.Errorf("PORT: %w", err)
		}
		cfg.Port = p
	}
	return cfg, nil
}

func getenvDefault(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
