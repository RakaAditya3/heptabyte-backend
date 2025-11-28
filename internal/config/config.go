package config

import (
	"log"
	"time"

	"os"

	"github.com/joho/godotenv"
)

type AppConfig struct {
	AppName        string
	Env            string
	Port           string
	ClientURL      string
	ClientProdURL  string
	DBHost         string
	DBPort         string
	DBUser         string
	DBPass         string
	DBName         string
	JWTSecret      string
	JWTExpires     time.Duration
	SupabaseURL    string
	SupabaseKey    string
	SupabaseBucket string
	SMTPHost       string
	SMTPPort       string
	SMTPUser       string
	SMTPPass       string
	LogLevel       string
}

var Cfg AppConfig

func LoadEnv() {
	// try load .env, fallback to environment
	if err := godotenv.Load(); err != nil {
		log.Println("no .env file found, using system environment")
	}

	Cfg = AppConfig{
		AppName:        getEnv("APP_NAME", "novalux-backend"),
		Env:            getEnv("APP_ENV", "development"),
		Port:           getEnv("APP_PORT", "8080"),
		ClientURL:      getEnv("CLIENT_URL", "http://localhost:3000"),
		ClientProdURL:  getEnv("CLIENT_PROD_URL", ""),
		DBHost:         getEnv("DB_HOST", "localhost"),
		DBPort:         getEnv("DB_PORT", "5432"),
		DBUser:         getEnv("DB_USER", "postgres"),
		DBPass:         getEnv("DB_PASS", "postgres"),
		DBName:         getEnv("DB_NAME", "heptabyte"),
		JWTSecret:      getEnv("JWT_SECRET", "secret"),
		JWTExpires:     parseDuration(getEnv("JWT_EXPIRES", "24h")),
		SupabaseURL:    getEnv("SUPABASE_URL", ""),
		SupabaseKey:    getEnv("SUPABASE_KEY", ""),
		SupabaseBucket: getEnv("SUPABASE_BUCKET", "novalux-storage"),
		SMTPHost:       getEnv("SMTP_HOST", ""),
		SMTPPort:       getEnv("SMTP_PORT", ""),
		SMTPUser:       getEnv("SMTP_USER", ""),
		SMTPPass:       getEnv("SMTP_PASS", ""),
		LogLevel:       getEnv("LOG_LEVEL", "debug"),
	}
}

func getEnv(key, fallback string) string {
	val := os.Getenv(key)
	if val == "" {
		return fallback
	}
	return val
}

func parseDuration(s string) time.Duration {
	d, err := time.ParseDuration(s)
	if err != nil {
		return 24 * time.Hour
	}
	return d
}
