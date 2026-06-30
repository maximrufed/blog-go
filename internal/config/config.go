package config

import "os"

type Config struct {
	GRCPAddr string
	HTTPAddr string
}

func Get() *Config {
	return &Config{
		GRCPAddr: getEnv("GRCPAddr", ":50051"),
		HTTPAddr: getEnv("HTTPAddr", ":8080"),
	}
}

func getEnv(key string, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
