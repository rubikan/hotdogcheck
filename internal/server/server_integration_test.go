package server

import (
	"bytes"
	"context"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"

	"hotdogcheck/internal/apierr"
	"hotdogcheck/internal/config"
	"hotdogcheck/internal/openai"
)

type stubReadinessChecker struct {
	err error
}

func (s stubReadinessChecker) Check(_ context.Context) error {
	return s.err
}

type stubClassifier struct {
	response *openai.Classification
	err      error
}

func (s stubClassifier) Classify(_ context.Context, _ []byte) (*openai.Classification, error) {
	if s.err != nil {
		return nil, s.err
	}
	return s.response, nil
}

func TestHealthz(t *testing.T) {
	app := newTestServer(t, stubReadinessChecker{}, stubClassifier{
		response: &openai.Classification{Result: "hotdog", Model: "test-model"},
	})

	request := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	recorder := httptest.NewRecorder()

	app.Router().ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", recorder.Code)
	}

	var payload map[string]string
	if err := json.Unmarshal(recorder.Body.Bytes(), &payload); err != nil {
		t.Fatalf("failed to parse healthz response: %v", err)
	}
	if payload["status"] != "ok" {
		t.Fatalf("unexpected healthz status payload: %#v", payload)
	}
}

func TestReadyzSuccess(t *testing.T) {
	app := newTestServer(t, stubReadinessChecker{}, stubClassifier{
		response: &openai.Classification{Result: "hotdog", Model: "test-model"},
	})

	request := httptest.NewRequest(http.MethodGet, "/readyz", nil)
	recorder := httptest.NewRecorder()

	app.Router().ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", recorder.Code)
	}
}

func TestReadyzFailure(t *testing.T) {
	app := newTestServer(t, stubReadinessChecker{err: context.DeadlineExceeded}, stubClassifier{
		response: &openai.Classification{Result: "hotdog", Model: "test-model"},
	})

	request := httptest.NewRequest(http.MethodGet, "/readyz", nil)
	recorder := httptest.NewRecorder()

	app.Router().ServeHTTP(recorder, request)
	if recorder.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected status 503, got %d", recorder.Code)
	}
}

func TestClassifySuccess(t *testing.T) {
	app := newTestServer(t, stubReadinessChecker{}, stubClassifier{
		response: &openai.Classification{Result: "hotdog", Model: "gpt-4.1-mini"},
	})

	request := multipartClassifyRequest(t, buildPNG(t))
	recorder := httptest.NewRecorder()

	app.Router().ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d body=%s", recorder.Code, recorder.Body.String())
	}

	var payload map[string]string
	if err := json.Unmarshal(recorder.Body.Bytes(), &payload); err != nil {
		t.Fatalf("failed to parse classify response: %v", err)
	}
	if payload["result"] != "hotdog" {
		t.Fatalf("unexpected classify result payload: %#v", payload)
	}
	if payload["model"] != "gpt-4.1-mini" {
		t.Fatalf("unexpected model payload: %#v", payload)
	}
	if payload["request_id"] == "" {
		t.Fatalf("expected request_id in classify response")
	}
}

func TestClassifyMapsUpstreamRateLimit(t *testing.T) {
	app := newTestServer(t, stubReadinessChecker{}, stubClassifier{
		err: &openai.ClassifyError{
			Status:  http.StatusTooManyRequests,
			Code:    apierr.CodeUpstreamRateLimited,
			Message: "rate limited",
		},
	})

	request := multipartClassifyRequest(t, buildPNG(t))
	recorder := httptest.NewRecorder()

	app.Router().ServeHTTP(recorder, request)
	if recorder.Code != http.StatusTooManyRequests {
		t.Fatalf("expected status 429, got %d", recorder.Code)
	}

	var payload struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
		RequestID string `json:"request_id"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &payload); err != nil {
		t.Fatalf("failed to parse error response: %v", err)
	}
	if payload.Error.Code != apierr.CodeUpstreamRateLimited {
		t.Fatalf("unexpected error code: %s", payload.Error.Code)
	}
	if payload.RequestID == "" {
		t.Fatalf("expected request_id in error payload")
	}
}

func TestClassifyRejectsUnknownErrorCodeFromDependencies(t *testing.T) {
	app := newTestServer(t, stubReadinessChecker{}, stubClassifier{
		err: &openai.ClassifyError{
			Status:  http.StatusBadRequest,
			Code:    "unknown_code",
			Message: "bad input",
		},
	})

	request := multipartClassifyRequest(t, buildPNG(t))
	recorder := httptest.NewRecorder()

	app.Router().ServeHTTP(recorder, request)
	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("expected status 500, got %d", recorder.Code)
	}

	var payload struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &payload); err != nil {
		t.Fatalf("failed to parse error response: %v", err)
	}
	if payload.Error.Code != apierr.CodeInternalError {
		t.Fatalf("unexpected error code: %s", payload.Error.Code)
	}
}

func newTestServer(t *testing.T, readiness stubReadinessChecker, classifier stubClassifier) *Server {
	t.Helper()

	cfg := config.Config{
		OpenAIAPIKey:              "test-key",
		OpenAIModel:               "gpt-4.1-mini",
		Port:                      "8080",
		MaxUploadMB:               10,
		MaxImageWidth:             8000,
		MaxImageHeight:            8000,
		MaxImagePixels:            40000000,
		OpenAITimeoutSeconds:      20,
		OpenAIMaxOutputTokens:     32,
		RateLimitUploadsPerWindow: 30,
		RateLimitWindowSeconds:    60,
		LogLevel:                  "info",
	}

	app, err := New(cfg, readiness)
	if err != nil {
		t.Fatalf("failed to create test server: %v", err)
	}

	app.classifier = classifier
	return app
}

func multipartClassifyRequest(t *testing.T, file []byte) *http.Request {
	t.Helper()

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)

	part, err := writer.CreateFormFile("image", "sample.png")
	if err != nil {
		t.Fatalf("failed to create multipart file: %v", err)
	}
	if _, err := part.Write(file); err != nil {
		t.Fatalf("failed to write multipart payload: %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("failed to close multipart writer: %v", err)
	}

	request := httptest.NewRequest(http.MethodPost, "/api/classify", &body)
	request.Header.Set("Content-Type", writer.FormDataContentType())
	return request
}

func buildPNG(t *testing.T) []byte {
	t.Helper()

	imageData := image.NewRGBA(image.Rect(0, 0, 1, 1))
	imageData.Set(0, 0, color.RGBA{R: 255, G: 0, B: 0, A: 255})

	var buffer bytes.Buffer
	if err := png.Encode(&buffer, imageData); err != nil {
		t.Fatalf("failed to encode test png: %v", err)
	}

	return buffer.Bytes()
}
