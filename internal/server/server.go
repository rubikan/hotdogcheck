package server

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"hotdogcheck/internal/apierr"
	"hotdogcheck/internal/config"
	"hotdogcheck/internal/openai"
	"hotdogcheck/internal/ratelimit"
	"hotdogcheck/internal/upload"
)

type readinessChecker interface {
	Check(ctx context.Context) error
}

type imageClassifier interface {
	Classify(ctx context.Context, pngData []byte) (*openai.Classification, error)
}

// Server bundles router handlers and dependencies.
type Server struct {
	config            config.Config
	router            chi.Router
	readiness         readinessChecker
	classifier        imageClassifier
	metrics           *serviceMetrics
	classifyBodyLimit int64
	uploadRateLimiter *ratelimit.SlidingWindowLimiter
	templateRenderer  *templateRenderer
	uploadProcessor   *upload.Processor
}

// New initializes the HTTP server dependencies and routes.
func New(cfg config.Config, checker readinessChecker) (*Server, error) {
	renderer, err := newTemplateRenderer()
	if err != nil {
		return nil, err
	}

	s := &Server{
		config:            cfg,
		router:            chi.NewRouter(),
		readiness:         checker,
		classifier:        openai.NewClassifier(cfg.OpenAIAPIKey, cfg.OpenAIModel, cfg.OpenAITimeoutSeconds, cfg.OpenAIMaxOutputTokens),
		metrics:           newServiceMetrics(),
		classifyBodyLimit: classifyBodyLimitBytes(cfg.MaxUploadMB),
		uploadRateLimiter: ratelimit.NewSlidingWindowLimiter(cfg.RateLimitUploadsPerWindow, cfg.RateLimitWindowSeconds),
		templateRenderer:  renderer,
		uploadProcessor:   upload.NewProcessor(cfg.MaxUploadMB, cfg.MaxImageWidth, cfg.MaxImageHeight, cfg.MaxImagePixels),
	}

	s.registerRoutes()
	return s, nil
}

// Router returns the HTTP router for this server.
func (s *Server) Router() chi.Router {
	return s.router
}

func (s *Server) registerRoutes() {
	s.router.Use(middleware.RequestID)
	s.router.Use(middleware.RealIP)
	s.router.Use(middleware.Recoverer)
	s.router.Use(securityHeadersMiddleware)
	s.router.Use(metricsMiddleware(s.metrics))
	s.router.Use(requestLoggingMiddleware)

	s.router.Get("/", s.handleIndex)
	s.router.Get("/healthz", s.handleHealthz)
	s.router.Get("/readyz", s.handleReadyz)
	s.router.Get("/metrics", s.metrics.metricsHandler)
	s.router.Post("/api/classify", s.handleClassify)
}

func (s *Server) handleHealthz(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{
		"status": "ok",
	})
}

func (s *Server) handleReadyz(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	if err := s.readiness.Check(ctx); err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{
			"status": "not_ready",
			"error":  err.Error(),
		})
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{
		"status": "ready",
	})
}

func (s *Server) handleClassify(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, s.classifyBodyLimit)

	clientIP := requestClientIP(r)
	allowed, retryAfter := s.uploadRateLimiter.Allow(clientIP, time.Now().UTC())
	if !allowed {
		retryAfterSeconds := int(math.Ceil(retryAfter.Seconds()))
		if retryAfterSeconds > 0 {
			w.Header().Set("Retry-After", strconv.Itoa(retryAfterSeconds))
		}
		s.metrics.incClassifyRateLimited()
		s.metrics.incClassifyError(apierr.CodeRateLimited)
		writeError(w, r, http.StatusTooManyRequests, apierr.CodeRateLimited, "Upload rate limit reached. Please retry later.")
		return
	}

	result, err := s.uploadProcessor.Process(r)
	if err != nil {
		var requestErr *upload.RequestError
		if errors.As(err, &requestErr) {
			s.metrics.incClassifyError(requestErr.Code)
			writeError(w, r, requestErr.Status, requestErr.Code, requestErr.Message)
			return
		}

		s.metrics.incClassifyError(apierr.CodeInternalError)
		writeError(w, r, http.StatusInternalServerError, apierr.CodeInternalError, "Failed to process uploaded image.")
		return
	}

	classification, classifyErr := s.classifier.Classify(r.Context(), result.PNGData)
	if classifyErr != nil {
		var providerErr *openai.ClassifyError
		if errors.As(classifyErr, &providerErr) {
			s.metrics.incClassifyError(providerErr.Code)
			writeError(w, r, providerErr.Status, providerErr.Code, providerErr.Message)
			return
		}

		s.metrics.incClassifyError(apierr.CodeInternalError)
		writeError(w, r, http.StatusInternalServerError, apierr.CodeInternalError, "Failed to classify image.")
		return
	}

	s.metrics.incClassifyOutcome(classification.Result)

	requestID := middleware.GetReqID(r.Context())
	writeJSON(w, http.StatusOK, map[string]string{
		"result":     classification.Result,
		"request_id": requestID,
		"model":      classification.Model,
	})
}

func classifyBodyLimitBytes(maxUploadMB int) int64 {
	const multipartOverheadBytes = 1 << 20
	return (int64(maxUploadMB) * 1024 * 1024) + multipartOverheadBytes
}

func requestClientIP(r *http.Request) string {
	remoteAddr := strings.TrimSpace(r.RemoteAddr)
	if remoteAddr == "" {
		return "unknown"
	}

	host, _, err := net.SplitHostPort(remoteAddr)
	if err == nil {
		return host
	}

	return remoteAddr
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, r *http.Request, status int, code, message string) {
	requestID := middleware.GetReqID(r.Context())
	if !apierr.IsAllowedCode(code) {
		status = http.StatusInternalServerError
		code = apierr.CodeInternalError
		message = "Internal server error."
	}

	writeJSON(w, status, map[string]any{
		"error": map[string]string{
			"code":    code,
			"message": message,
		},
		"request_id": requestID,
	})
}
