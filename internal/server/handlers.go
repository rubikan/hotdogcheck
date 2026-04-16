package server

import (
	"net/http"
)

type indexViewData struct {
	Title string
}

func (s *Server) handleIndex(w http.ResponseWriter, _ *http.Request) {
	if err := s.templateRenderer.Render(w, "index.html", indexViewData{
		Title: "Hotdog Check",
	}); err != nil {
		http.Error(w, "Failed to render page.", http.StatusInternalServerError)
	}
}
