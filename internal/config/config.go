package config

import (
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	DB struct {
		URI string
	}
	Server struct {
		Port string
	}
	Session struct {
		SecretKey string
	}
}

func Load() (*Config, error) {
	// Загружаем .env файл. Если его нет – используем системные переменные.
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, relying on system environment variables")
	}

	cfg := &Config{}

	// Проверяем, что все необходимые переменные заданы
	requiredVars := []string{"DB_USER", "DB_PASS", "DB_HOST", "DB_PORT", "DB_NAME"}
	for _, v := range requiredVars {
		if os.Getenv(v) == "" {
			return nil, fmt.Errorf("missing required environment variable: %s", v)
		}
	}

	// Формируем строку подключения
	cfg.DB.URI = fmt.Sprintf("user=%s password=%s host=%s port=%s dbname=%s sslmode=disable",
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASS"),
		os.Getenv("DB_HOST"),
		os.Getenv("DB_PORT"),
		os.Getenv("DB_NAME"),
	)

	// Для отладки можно раскомментировать:
	// log.Printf("DB URI: %s", cfg.DB.URI)

	// Server configuration
	cfg.Server.Port = os.Getenv("SERVER_PORT")
	if cfg.Server.Port == "" {
		cfg.Server.Port = "8080"
	}

	// Session configuration
	cfg.Session.SecretKey = os.Getenv("SESSION_SECRET")
	if cfg.Session.SecretKey == "" {
		cfg.Session.SecretKey = "secret-key"
	}

	return cfg, nil
}
