package config

import (
	"fmt"
	"os"
	"strings"
)

type Config struct {
	AppName       string
	HTTPPort      string
	AutoMigrate   bool
	DBLogLevel    string
	JWTSecret     string
	AdminEmail    string
	AdminPassword string

	MySQLHost     string
	MySQLPort     string
	MySQLUser     string
	MySQLPassword string
	MySQLDatabase string

	RedisAddr     string
	RedisUsername string
	RedisPassword string
	RedisDB       int
}

func Load() Config {
	loadDotEnv(".env")
	loadDotEnv("../.env")

	return Config{
		AppName:       env("APP_NAME", "Financial Account System"),
		HTTPPort:      env("HTTP_PORT", env("PORT", "8080")),
		AutoMigrate:   envBool("AUTO_MIGRATE", true),
		DBLogLevel:    env("DB_LOG_LEVEL", "error"),
		JWTSecret:     env("JWT_SECRET", "change-me-in-production"),
		AdminEmail:    env("ADMIN_EMAIL", "admin@example.com"),
		AdminPassword: env("ADMIN_PASSWORD", "Admin@123456"),

		MySQLHost:     env("MYSQL_HOST", "127.0.0.1"),
		MySQLPort:     env("MYSQL_PORT", "3306"),
		MySQLUser:     env("MYSQL_USER", "financial"),
		MySQLPassword: env("MYSQL_PASSWORD", "financial_pass"),
		MySQLDatabase: env("MYSQL_DATABASE", "financial_system"),

		RedisAddr:     env("REDIS_ADDR", "127.0.0.1:6379"),
		RedisUsername: env("REDIS_USERNAME", ""),
		RedisPassword: env("REDIS_PASSWORD", ""),
		RedisDB:       0,
	}
}

func (c Config) DatabaseDSN() string {
	return fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		c.MySQLUser, c.MySQLPassword, c.MySQLHost, c.MySQLPort, c.MySQLDatabase)
}

func env(key string, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func envBool(key string, fallback bool) bool {
	value := strings.ToLower(strings.TrimSpace(os.Getenv(key)))
	if value == "" {
		return fallback
	}
	return value == "1" || value == "true" || value == "yes" || value == "on"
}

func loadDotEnv(path string) {
	content, err := os.ReadFile(path)
	if err != nil {
		return
	}
	for _, line := range strings.Split(string(content), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		value = strings.Trim(strings.TrimSpace(value), `"'`)
		if key == "" || os.Getenv(key) != "" {
			continue
		}
		_ = os.Setenv(key, value)
	}
}
