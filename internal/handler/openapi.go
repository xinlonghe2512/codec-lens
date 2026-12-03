package handler

import (
	"fmt"
	"net/http"
	"os"

	"github.com/xinlonghe2512/codec-lens/internal/server"
)

type OpenAPIHandler struct {
	Handler
}

func NewOpenAPIHandler(s *server.Server) *OpenAPIHandler {
	return &OpenAPIHandler{
		Handler: NewHandler(s),
	}
}

func (h *OpenAPIHandler) ServeOpenAPIUI(w http.ResponseWriter, r *http.Request) {
	templateBytes, err := os.ReadFile("static/openapi.html")

	if err != nil {
		http.Error(
			w,
			fmt.Sprintf("failed to read OpenAPI UI template: %v", err),
			http.StatusInternalServerError,
		)
		return
	}

	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Content-Type", "text/html; charset=utf-8")

	w.WriteHeader(http.StatusOK)

	if _, err := w.Write(templateBytes); err != nil {
		// At this point the response may already have been partially written,
		// so there's generally nothing useful left to do with the error.
		return
	}
}
