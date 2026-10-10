package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	HTTPPort       string
	FrontendOrigin string
	DBHost         string
	DBPort         string
	DBName         string
	DBUser         string
	DBPassword     string
}

func Load() (Config, error) {
	if err := godotenv.Load(); err != nil && !os.IsNotExist(err) {
		return Config{}, fmt.Errorf("ler arquivo .env: %w", err)
	}

	cfg := Config{
		HTTPPort:       value("HTTP_PORT", "8080"),
		FrontendOrigin: value("FRONTEND_ORIGIN", "http://localhost:5173"),
		DBHost:         value("DB_HOST", "127.0.0.1"),
		DBPort:         value("DB_PORT", "3307"),
		DBName:         value("DB_NAME", "mydb"),
		DBUser:         os.Getenv("DB_USER"),
		DBPassword:     os.Getenv("DB_PASSWORD"),
	}
	for name, port := range map[string]string{"HTTP_PORT": cfg.HTTPPort, "DB_PORT": cfg.DBPort} {
		number, err := strconv.Atoi(port)
		if err != nil || number < 1 || number > 65535 {
			return Config{}, fmt.Errorf("%s deve ser uma porta entre 1 e 65535", name)
		}
	}
	if cfg.DBUser == "" || cfg.DBPassword == "" {
		return Config{}, fmt.Errorf("configure DB_USER e DB_PASSWORD no ambiente ou em backend/.env")
	}
	return cfg, nil
}

func value(name, fallback string) string {
	if result := strings.TrimSpace(os.Getenv(name)); result != "" {
		return result
	}
	return fallback
}
