package config

import (
	"fmt"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	Port                string
	FrontendURL         string
	StripeSecretKey     string
	StripeWebhookSecret string
	DatabaseURL         string
}

func Load() (Config, error) {
	_ = godotenv.Load() // đọc backend/.env nếu có
	c := Config{
		Port:                envOr("PORT", "8080"),
		FrontendURL:         envOr("FRONTEND_URL", "http://localhost:5173"),
		StripeSecretKey:     os.Getenv("STRIPE_SECRET_KEY"),
		StripeWebhookSecret: os.Getenv("STRIPE_WEBHOOK_SECRET"),
		DatabaseURL:         os.Getenv("DATABASE_URL"),
	}
	var missing []string
	for _, kv := range [][2]string{
		{"STRIPE_SECRET_KEY", c.StripeSecretKey},
		{"STRIPE_WEBHOOK_SECRET", c.StripeWebhookSecret},
		{"DATABASE_URL", c.DatabaseURL},
	} {
		if kv[1] == "" {
			missing = append(missing, kv[0])
		}
	}
	if len(missing) > 0 {
		return c, fmt.Errorf("missing env %s (xem backend/.env.example)", strings.Join(missing, ", "))
	}
	return c, nil
}

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
