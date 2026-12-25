package config

import (
	"os"
	"strconv"
	"strings"
)

type Config struct {
	Port           string
	DBPath         string
	UploadDir      string
	SeedMediaDir   string
	AllowedOrigins []string
	CookieSecure   bool
	AdminEmail     string
	AdminPassword  string
	AdminName      string
	SessionTTLHrs  int
	AutoSeed       bool
	PublicBaseURL  string
}

func Load() Config {
	return Config{
		Port:           getEnv("PORT", "8080"),
		DBPath:         getEnv("DB_PATH", "./data/agnibtrans.db"),
		UploadDir:      getEnv("UPLOAD_DIR", "./uploads"),
		SeedMediaDir:   getEnv("SEED_MEDIA_DIR", "./seed_media"),
		AllowedOrigins: splitCSV(getEnv("ALLOWED_ORIGINS", "http://localhost:4321,http://localhost:8080,https://rentalmobilvipjogja.com")),
		CookieSecure:   getEnvBool("COOKIE_SECURE", false),
		AdminEmail:     getEnv("ADMIN_EMAIL", "admin@rentalmobilvipjogja.com"),
		AdminPassword:  getEnv("ADMIN_PASSWORD", "AgniVIP2026!"),
		AdminName:      getEnv("ADMIN_NAME", "Admin Agni B Trans"),
		SessionTTLHrs:  getEnvInt("SESSION_TTL_HOURS", 24*7),
		AutoSeed:       getEnvBool("AUTO_SEED", true),
		PublicBaseURL:  strings.TrimRight(getEnv("PUBLIC_BASE_URL", "https://rentalmobilvipjogja.com"), "/"),
	}
}

func getEnv(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func getEnvBool(key string, fallback bool) bool {
	v := strings.TrimSpace(strings.ToLower(os.Getenv(key)))
	if v == "" {
		return fallback
	}
	return v == "1" || v == "true" || v == "yes"
}

func getEnvInt(key string, fallback int) int {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return fallback
	}
	return n
}

func splitCSV(s string) []string {
	var out []string
	for _, part := range strings.Split(s, ",") {
		p := strings.TrimSpace(part)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}
