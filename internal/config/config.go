package config

import (
	"errors"
	"net/url"
	"os"
	"time"

	"github.com/joho/godotenv"
)

/**
 * Config holds every setting the app reads from the environment.
 */
type Config struct {
	AppName, AppEnv, AppPort                   string
	DBHost, DBPort, DBName, DBUser, DBPassword string
	DBSSLMode                                  string
	JWTSecret                                  string
	JWTTTL                                     time.Duration
}

/**
 * Load reads .env (if present), then the process environment, which wins.
 */
func Load() (*Config, error) {
	_ = godotenv.Load()

	c := &Config{
		AppName:    env("APP_NAME", "KOT Software"),
		AppEnv:     env("APP_ENV", "development"),
		AppPort:    env("APP_PORT", "8080"),
		DBHost:     env("DB_HOST", "127.0.0.1"),
		DBPort:     env("DB_PORT", "5432"),
		DBName:     env("DB_DATABASE", ""),
		DBUser:     env("DB_USERNAME", ""),
		DBPassword: env("DB_PASSWORD", ""),
		DBSSLMode:  env("DB_SSLMODE", "disable"),
		JWTSecret:  env("JWT_SECRET", ""),
	}
	if c.DBName == "" || c.DBUser == "" {
		return nil, errors.New("DB_DATABASE and DB_USERNAME must be set")
	}

	ttl, err := time.ParseDuration(env("JWT_TTL", "12h"))
	if err != nil || ttl <= 0 {
		return nil, errors.New("JWT_TTL must be a duration such as 12h or 30m")
	}
	c.JWTTTL = ttl
	return c, nil
}

/**
 * DatabaseURL builds a postgres:// URL with credentials safely escaped.
 */
func (c *Config) DatabaseURL() string {
	return (&url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(c.DBUser, c.DBPassword),
		Host:     c.DBHost + ":" + c.DBPort,
		Path:     c.DBName,
		RawQuery: "sslmode=" + url.QueryEscape(c.DBSSLMode),
	}).String()
}

/**
 * IsProduction reports whether APP_ENV is "production".
 */
func (c *Config) IsProduction() bool { return c.AppEnv == "production" }

/**
 * env returns the variable's value, or fallback when it is empty.
 */
func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
