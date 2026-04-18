package upload

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestProcessSampleCorpus(t *testing.T) {
	processor := NewProcessor(20, 8000, 8000, 40000000)
	corpusDir := filepath.Join("testdata", "corpus")

	entries, err := os.ReadDir(corpusDir)
	if err != nil {
		t.Fatalf("failed to read corpus directory: %v", err)
	}

	seenExtensions := map[string]bool{}
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		name := entry.Name()
		ext := strings.ToLower(filepath.Ext(name))
		seenExtensions[ext] = true

		fileBytes, readErr := os.ReadFile(filepath.Join(corpusDir, name))
		if readErr != nil {
			t.Fatalf("failed to read corpus file %s: %v", name, readErr)
		}

		request := multipartRequest(t, "image", name, fileBytes)
		result, processErr := processor.Process(request)
		if processErr != nil {
			t.Fatalf("expected corpus file %s to pass, got error: %v", name, processErr)
		}

		if len(result.PNGData) == 0 {
			t.Fatalf("expected non-empty normalized png for %s", name)
		}
		if result.Width <= 0 || result.Height <= 0 {
			t.Fatalf("expected positive dimensions for %s, got %dx%d", name, result.Width, result.Height)
		}
	}

	required := []string{".jpeg", ".png", ".webp", ".gif", ".heic", ".heif", ".svg"}
	for _, ext := range required {
		if !seenExtensions[ext] {
			t.Fatalf("expected corpus to include %s sample", ext)
		}
	}
}
