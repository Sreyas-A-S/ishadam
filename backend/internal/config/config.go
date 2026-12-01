package config

import (
	"fmt"
	"os"
	"strings"
)

// Config holds application configuration loaded from environment variables.
type Config struct {
	Port          string
	AdminPath     string
	AdminUser     string
	AdminPass     string
	SessionSecret string
	CookieSecure  bool
	DBHost        string
	DBPort        string
	DBUser        string
	DBPass        string
	DBName        string
	DBSSLMode     string
}

// Load reads configuration from environment variables with sensible defaults.
func Load() *Config {
	adminPath := getEnv("ADMIN_PATH", "/ishadam-panel")
	if !strings.HasPrefix(adminPath, "/") {
		adminPath = "/" + adminPath
	}
	adminPath = strings.TrimRight(adminPath, "/")

	return &Config{
		Port:          getEnv("PORT", "8080"),
		AdminPath:     adminPath,
		AdminUser:     getEnv("ADMIN_USER", "admin"),
		AdminPass:     getEnv("ADMIN_PASS", "changeme123"),
		SessionSecret: getEnv("ADMIN_SESSION_SECRET", "change-this-secret-in-production"),
		CookieSecure:  getEnv("COOKIE_SECURE", "false") == "true",
		DBHost:        getEnv("DB_HOST", "localhost"),
		DBPort:        getEnv("DB_PORT", "5432"),
		DBUser:        getEnv("DB_USER", "postgres"),
		DBPass:        getEnv("DB_PASSWORD", "postgres"),
		DBName:        getEnv("DB_NAME", "ishadam"),
		DBSSLMode:     getEnv("DB_SSLMODE", "disable"),
	}
}

// DSN returns the PostgreSQL connection string.
func (c *Config) DSN() string {
	return fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=%s TimeZone=UTC",
		c.DBHost, c.DBUser, c.DBPass, c.DBName, c.DBPort, c.DBSSLMode,
	)
}

func getEnv(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}
