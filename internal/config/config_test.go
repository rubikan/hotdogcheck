package config

import (
	"testing"
)

func TestLoadFromEnvDefaults(t *testing.T) {
	t.Setenv("OPENAI_API_KEY", "test-key")
	t.Setenv("OPENAI_MODEL", "")
	t.Setenv("PORT", "")
	t.Setenv("MAX_UPLOAD_MB", "")
	t.Setenv("MAX_IMAGE_WIDTH", "")
	t.Setenv("MAX_IMAGE_HEIGHT", "")
	t.Setenv("MAX_IMAGE_PIXELS", "")
	t.Setenv("OPENAI_TIMEOUT_SECONDS", "")
	t.Setenv("OPENAI_MAX_OUTPUT_TOKENS", "")
	t.Setenv("RATE_LIMIT_UPLOADS_PER_WINDOW", "")
	t.Setenv("RATE_LIMIT_WINDOW_SECONDS", "")
	t.Setenv("LOG_LEVEL", "")

	cfg, err := LoadFromEnv()
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if cfg.LogLevel != defaultLogLevel {
		t.Fatalf("expected default log level %q, got %q", defaultLogLevel, cfg.LogLevel)
	}
	if cfg.MaxImageWidth != defaultMaxImageWidth {
		t.Fatalf("expected default max image width %d, got %d", defaultMaxImageWidth, cfg.MaxImageWidth)
	}
	if cfg.MaxImageHeight != defaultMaxImageHeight {
		t.Fatalf("expected default max image height %d, got %d", defaultMaxImageHeight, cfg.MaxImageHeight)
	}
	if cfg.MaxImagePixels != defaultMaxImagePixels {
		t.Fatalf("expected default max image pixels %d, got %d", defaultMaxImagePixels, cfg.MaxImagePixels)
	}
}

func TestLoadFromEnvNormalizesWarningLogLevel(t *testing.T) {
	t.Setenv("OPENAI_API_KEY", "test-key")
	t.Setenv("LOG_LEVEL", "warning")

	cfg, err := LoadFromEnv()
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if cfg.LogLevel != "warn" {
		t.Fatalf("expected normalized log level warn, got %q", cfg.LogLevel)
	}
}

func TestLoadFromEnvRejectsInvalidLogLevel(t *testing.T) {
	t.Setenv("OPENAI_API_KEY", "test-key")
	t.Setenv("LOG_LEVEL", "trace")

	_, err := LoadFromEnv()
	if err == nil {
		t.Fatalf("expected error for invalid log level")
	}
}

func TestLoadFromEnvRejectsInvalidMaxImageDimensions(t *testing.T) {
	t.Setenv("OPENAI_API_KEY", "test-key")
	t.Setenv("MAX_IMAGE_WIDTH", "0")

	_, err := LoadFromEnv()
	if err == nil {
		t.Fatalf("expected error for invalid MAX_IMAGE_WIDTH")
	}
}

func TestLoadFromEnvRejectsInvalidMaxImagePixels(t *testing.T) {
	t.Setenv("OPENAI_API_KEY", "test-key")
	t.Setenv("MAX_IMAGE_PIXELS", "abc")

	_, err := LoadFromEnv()
	if err == nil {
		t.Fatalf("expected error for invalid MAX_IMAGE_PIXELS")
	}
}

func TestLoadFromEnvRequiresAPIKey(t *testing.T) {
	t.Setenv("OPENAI_API_KEY", "")

	_, err := LoadFromEnv()
	if err == nil {
		t.Fatalf("expected error when OPENAI_API_KEY is missing")
	}
}
