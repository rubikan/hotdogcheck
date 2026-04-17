package server

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"hotdogcheck/internal/config"
	"hotdogcheck/internal/upload"
)

type readinessChecker interface {
	Check(ctx context.Context) error
}

// Server bundles router handlers and dependencies.
type Server struct {
	config           config.Config
	router           chi.Router
	readiness        readinessChecker
	templateRenderer *templateRenderer
	uploadProcessor  *upload.Processor
}

// New initializes the HTTP server dependencies and routes.
func New(cfg config.Config, checker readinessChecker) (*Server, error) {
	renderer, err := newTemplateRenderer()
	if err != nil {
		return nil, err
	}

	s := &Server{
		config:           cfg,
		router:           chi.NewRouter(),
		readiness:        checker,
		templateRenderer: renderer,
		uploadProcessor:  upload.NewProcessor(cfg.MaxUploadMB),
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

	s.router.Get("/", s.handleIndex)
	s.router.Get("/healthz", s.handleHealthz)
	s.router.Get("/readyz", s.handleReadyz)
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
	result, err := s.uploadProcessor.Process(r)
	if err != nil {
		var requestErr *upload.RequestError
		if errors.As(err, &requestErr) {
			writeError(w, r, requestErr.Status, requestErr.Code, requestErr.Message)
			return
		}

		writeError(w, r, http.StatusInternalServerError, "internal_error", "Failed to process uploaded image.")
		return
	}

	_ = result

	writeError(w, r, http.StatusNotImplemented, "internal_error", "Classification endpoint is not implemented yet.")
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, r *http.Request, status int, code, message string) {
	requestID := middleware.GetReqID(r.Context())

	writeJSON(w, status, map[string]any{
		"error": map[string]string{
			"code":    code,
			"message": message,
		},
		"request_id": requestID,
	})
}
