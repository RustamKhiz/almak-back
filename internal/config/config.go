package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	Port                 string
	DBHost               string
	DBPort               string
	DBUser               string
	DBPass               string
	DBName               string
	JWTSecret            string
	FrontendOrigins      []string
	AIOrderDraftsEnabled bool
	DeepSeekAPIKey       string
	DeepSeekModel        string
	DeepSeekBaseURL      string
	WhisperDirectory     string
	PrintChromiumPath    string
}

func LoadConfig() (Config, error) {
	wd, err := os.Getwd()
	if err == nil {
		envPath := filepath.Join(wd, ".env")

		if _, statErr := os.Stat(envPath); statErr == nil {
			if loadErr := godotenv.Overload(envPath); loadErr != nil {
				return Config{}, fmt.Errorf("не удалось загрузить .env из %s: %w", envPath, loadErr)
			}
		} else if !errors.Is(statErr, os.ErrNotExist) {
			return Config{}, fmt.Errorf("не удалось проверить .env в %s: %w", envPath, statErr)
		}
	}

	cfg := Config{
		Port:                 getEnv("PORT", "8080"),
		DBHost:               os.Getenv("DB_HOST"),
		DBPort:               os.Getenv("DB_PORT"),
		DBUser:               os.Getenv("DB_USER"),
		DBPass:               os.Getenv("DB_PASSWORD"),
		DBName:               os.Getenv("DB_NAME"),
		JWTSecret:            os.Getenv("JWT_SECRET"),
		FrontendOrigins:      getFrontendOrigins(),
		AIOrderDraftsEnabled: strings.EqualFold(os.Getenv("AI_ORDER_DRAFTS_ENABLED"), "true"),
		DeepSeekAPIKey:       os.Getenv("DEEPSEEK_API_KEY"),
		DeepSeekModel:        getEnv("DEEPSEEK_MODEL", "deepseek-flash"),
		DeepSeekBaseURL:      getEnv("DEEPSEEK_BASE_URL", "https://api.deepseek.com"),
		WhisperDirectory:     getEnv("WHISPER_DIRECTORY", "/opt/almak-whisper"),
		PrintChromiumPath:    os.Getenv("PRINT_CHROMIUM_PATH"),
	}

	if err := validate(cfg); err != nil {
		return Config{}, err
	}

	return cfg, nil
}

func getFrontendOrigins() []string {
	raw := os.Getenv("FRONTEND_ORIGINS")
	if strings.TrimSpace(raw) == "" {
		return []string{
			"http://localhost:4200",
			"https://almakk.ru",
			"http://almakk.ru",
			"https://www.almakk.ru",
			"http://www.almakk.ru",
			"http://5.42.120.239",
		}
	}

	parts := strings.Split(raw, ",")
	origins := make([]string, 0, len(parts))
	for _, part := range parts {
		origin := strings.TrimSpace(part)
		if origin != "" {
			origins = append(origins, origin)
		}
	}

	if len(origins) == 0 {
		return []string{"http://localhost:4200"}
	}

	return origins
}

func getEnv(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}

func validate(cfg Config) error {
	if cfg.DBHost == "" || cfg.DBPort == "" || cfg.DBUser == "" || cfg.DBName == "" || cfg.JWTSecret == "" {
		return fmt.Errorf("не заданы обязательные переменные окружения: DB_HOST, DB_PORT, DB_USER, DB_NAME, JWT_SECRET")
	}
	return nil
}
