package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	Environment     string
	HTTPAddr        string
	DatabaseURL     string
	JWTSigningKey   []byte
	AccessTokenTTL  time.Duration
	RefreshTokenTTL time.Duration
	CookieDomain    string
	CookieSecure    bool
	AuthRateLimit   int
}

func Load() (Config, error) {
	// Load variables from a .env file in the working directory.
	// A missing file is fine. Variables already set in the environment
	// take precedence over values in the file.
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		return Config{}, fmt.Errorf("reading .env: %w", err)
	}

	c := Config{Environment: env("APP_ENV", "development"), HTTPAddr: env("HTTP_ADDR", ":8080"), DatabaseURL: os.Getenv("DATABASE_URL"), CookieDomain: os.Getenv("COOKIE_DOMAIN"), AccessTokenTTL: 15 * time.Minute, RefreshTokenTTL: 7 * 24 * time.Hour, AuthRateLimit: 10}
	key := os.Getenv("JWT_SIGNING_KEY")
	if c.DatabaseURL == "" {
		return c, fmt.Errorf("DATABASE_URL is required")
	}
	if len(key) < 32 {
		return c, fmt.Errorf("JWT_SIGNING_KEY must be at least 32 bytes")
	}
	c.JWTSigningKey = []byte(key)
	var err error
	if value := os.Getenv("ACCESS_TOKEN_TTL"); value != "" {
		c.AccessTokenTTL, err = time.ParseDuration(value)
		if err != nil || c.AccessTokenTTL <= 0 {
			return c, fmt.Errorf("ACCESS_TOKEN_TTL must be a positive duration")
		}
	}
	if value := os.Getenv("REFRESH_TOKEN_TTL"); value != "" {
		c.RefreshTokenTTL, err = time.ParseDuration(value)
		if err != nil || c.RefreshTokenTTL <= 0 {
			return c, fmt.Errorf("REFRESH_TOKEN_TTL must be a positive duration")
		}
	}
	if value := os.Getenv("COOKIE_SECURE"); value != "" {
		c.CookieSecure, err = strconv.ParseBool(value)
		if err != nil {
			return c, fmt.Errorf("COOKIE_SECURE must be a boolean")
		}
	}
	if value := os.Getenv("RATE_LIMIT_AUTH"); value != "" {
		c.AuthRateLimit, err = strconv.Atoi(value)
		if err != nil || c.AuthRateLimit < 1 {
			return c, fmt.Errorf("RATE_LIMIT_AUTH must be a positive integer")
		}
	}
	return c, nil
}

func env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
