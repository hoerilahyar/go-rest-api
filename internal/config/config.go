package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
	JWTSecret  string
}

func LoadConfig() *Config {
	// Load .env file
	err := godotenv.Load()
	if err != nil {
		log.Printf("⚠️  No .env file found, using environment variables")
	}

	cfg := &Config{
		DBHost:     getEnv("DB_HOST", "localhost"),
		DBPort:     getEnv("DB_PORT", "3306"),
		DBUser:     getEnv("DB_USER", "root"),
		DBPassword: getEnv("DB_PASSWORD", ""),
		DBName:     getEnv("DB_NAME", "go_rest_api"),
		JWTSecret:  getEnv("JWT_SECRET", "your-secret-key"),
	}

	// Print semua config values
	log.Printf("📋 Loaded Configuration:")
	log.Printf("   DB Host: %s", cfg.DBHost)
	log.Printf("   DB Port: %s", cfg.DBPort)
	log.Printf("   DB User: %s", cfg.DBUser)
	log.Printf("   DB Name: %s", cfg.DBName)
	log.Printf("   DB Password: %s", maskPassword(cfg.DBPassword))
	log.Printf("   JWT Secret: %s", maskSecret(cfg.JWTSecret))

	return cfg
}

func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		log.Printf("⚠️  Environment variable %s not set, using default: %s", key, defaultValue)
		return defaultValue
	}
	return value
}

func maskPassword(password string) string {
	if password == "" {
		return "<empty>"
	}
	return "****"
}

func maskSecret(secret string) string {
	if len(secret) > 8 {
		return secret[:4] + "****" + secret[len(secret)-4:]
	}
	return "****"
}
