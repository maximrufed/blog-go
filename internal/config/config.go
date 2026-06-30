package config

import "os"

type Config struct {
	GRCPAddr    string
	HTTPAddr    string
	DB_HOST     string
	DB_PORT     string
	DB_USER     string
	DB_PASSWORD string
	DB_NAME     string
	REDIS_ADDR  string
}

func Get() *Config {
	return &Config{
		GRCPAddr:    getEnv("GRCPAddr", ":50051"),
		HTTPAddr:    getEnv("HTTPAddr", ":8080"),
		DB_HOST:     getEnv("DB_HOST", "postgres"),
		DB_PORT:     getEnv("DB_PORT", "5432"),
		DB_USER:     getEnv("DB_USER", "user1"),
		DB_PASSWORD: getEnv("DB_PASSWORD", "secret123"),
		DB_NAME:     getEnv("DB_NAME", "blog"),
		REDIS_ADDR:  getEnv("REDIS_ADDR", "redis:6379"),
	}
}

func getEnv(key string, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
