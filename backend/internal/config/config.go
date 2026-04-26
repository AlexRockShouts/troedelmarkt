package config

import "os"

const PlatformFeeRate = 0.025

type Config struct {
	Port                string
	DatabaseURL         string
	JWTSecret           string
	FrontendURL         string
	UploadsDir          string
	XAIAPIKey           string
	StripeSecretKey     string
	StripeWebhookSecret string
	SendcloudPublicKey  string
	SendcloudSecretKey  string
	SwissPostAPIKey     string
	DeepLAPIKey         string
	DeepLAPIURL         string
}

func Load() *Config {
	return &Config{
		Port:                getEnv("PORT", "8080"),
		DatabaseURL:         mustEnv("DATABASE_URL"),
		JWTSecret:           mustEnv("JWT_SECRET"),
		FrontendURL:         getEnv("FRONTEND_URL", "http://localhost:3000"),
		UploadsDir:          getEnv("UPLOADS_DIR", "./uploads"),
		XAIAPIKey:           mustEnv("XAI_API_KEY"),
		StripeSecretKey:     mustEnv("STRIPE_SECRET_KEY"),
		StripeWebhookSecret: mustEnv("STRIPE_WEBHOOK_SECRET"),
		SendcloudPublicKey:  getEnv("SENDCLOUD_PUBLIC_KEY", ""),
		SendcloudSecretKey:  getEnv("SENDCLOUD_SECRET_KEY", ""),
		SwissPostAPIKey:     getEnv("SWISSPOST_API_KEY", ""),
		DeepLAPIKey:         mustEnv("DEEPL_API_KEY"),
		DeepLAPIURL:         getEnv("DEEPL_API_URL", "https://api-free.deepl.com/v2"),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func mustEnv(key string) string {
	v := os.Getenv(key)
	if v == "" {
		panic("required environment variable not set: " + key)
	}
	return v
}
