package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

const (
	defaultOpenAIModel            = "gpt-4.1-mini"
	defaultPort                   = "8080"
	defaultMaxUploadMB            = 10
	defaultMaxImageWidth          = 8000
	defaultMaxImageHeight         = 8000
	defaultMaxImagePixels         = 40000000
	defaultOpenAITimeoutSeconds   = 20
	defaultOpenAIMaxOutputTokens  = 32
	defaultRateLimitUploadsWindow = 30
	defaultRateLimitWindowSeconds = 60
	defaultLogLevel               = "info"
)

// Config stores all runtime configuration loaded from environment variables.
type Config struct {
	OpenAIAPIKey              string
	OpenAIModel               string
	Port                      string
	MaxUploadMB               int
	MaxImageWidth             int
	MaxImageHeight            int
	MaxImagePixels            int
	OpenAITimeoutSeconds      int
	OpenAIMaxOutputTokens     int
	RateLimitUploadsPerWindow int
	RateLimitWindowSeconds    int
	LogLevel                  string
}

// LoadFromEnv parses environment variables and validates required values.
func LoadFromEnv() (Config, error) {
	openAIKey := strings.TrimSpace(os.Getenv("OPENAI_API_KEY"))
	if openAIKey == "" {
		return Config{}, fmt.Errorf("OPENAI_API_KEY is required")
	}

	maxUploadMB, err := intFromEnv("MAX_UPLOAD_MB", defaultMaxUploadMB)
	if err != nil {
		return Config{}, err
	}

	maxImageWidth, err := intFromEnv("MAX_IMAGE_WIDTH", defaultMaxImageWidth)
	if err != nil {
		return Config{}, err
	}

	maxImageHeight, err := intFromEnv("MAX_IMAGE_HEIGHT", defaultMaxImageHeight)
	if err != nil {
		return Config{}, err
	}

	maxImagePixels, err := intFromEnv("MAX_IMAGE_PIXELS", defaultMaxImagePixels)
	if err != nil {
		return Config{}, err
	}

	timeoutSeconds, err := intFromEnv("OPENAI_TIMEOUT_SECONDS", defaultOpenAITimeoutSeconds)
	if err != nil {
		return Config{}, err
	}

	maxOutputTokens, err := intFromEnv("OPENAI_MAX_OUTPUT_TOKENS", defaultOpenAIMaxOutputTokens)
	if err != nil {
		return Config{}, err
	}

	uploadsPerWindow, err := intFromEnv("RATE_LIMIT_UPLOADS_PER_WINDOW", defaultRateLimitUploadsWindow)
	if err != nil {
		return Config{}, err
	}

	windowSeconds, err := intFromEnv("RATE_LIMIT_WINDOW_SECONDS", defaultRateLimitWindowSeconds)
	if err != nil {
		return Config{}, err
	}

	port := strings.TrimSpace(os.Getenv("PORT"))
	if port == "" {
		port = defaultPort
	}

	model := strings.TrimSpace(os.Getenv("OPENAI_MODEL"))
	if model == "" {
		model = defaultOpenAIModel
	}

	logLevel, err := logLevelFromEnv("LOG_LEVEL", defaultLogLevel)
	if err != nil {
		return Config{}, err
	}

	return Config{
		OpenAIAPIKey:              openAIKey,
		OpenAIModel:               model,
		Port:                      port,
		MaxUploadMB:               maxUploadMB,
		MaxImageWidth:             maxImageWidth,
		MaxImageHeight:            maxImageHeight,
		MaxImagePixels:            maxImagePixels,
		OpenAITimeoutSeconds:      timeoutSeconds,
		OpenAIMaxOutputTokens:     maxOutputTokens,
		RateLimitUploadsPerWindow: uploadsPerWindow,
		RateLimitWindowSeconds:    windowSeconds,
		LogLevel:                  logLevel,
	}, nil
}

func intFromEnv(key string, defaultValue int) (int, error) {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return defaultValue, nil
	}

	value, err := strconv.Atoi(raw)
	if err != nil {
		return 0, fmt.Errorf("%s must be a valid integer: %w", key, err)
	}
	if value <= 0 {
		return 0, fmt.Errorf("%s must be greater than 0", key)
	}

	return value, nil
}

func logLevelFromEnv(key, defaultValue string) (string, error) {
	raw := strings.ToLower(strings.TrimSpace(os.Getenv(key)))
	if raw == "" {
		return defaultValue, nil
	}

	switch raw {
	case "debug", "info", "warn", "warning", "error":
		if raw == "warning" {
			return "warn", nil
		}
		return raw, nil
	default:
		return "", fmt.Errorf("%s must be one of: debug, info, warn, error", key)
	}
}
