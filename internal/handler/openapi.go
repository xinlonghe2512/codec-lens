package handler

import (
	"net/http"

	httpSwagger "github.com/swaggo/http-swagger"
)

type OpenAPIHandler struct {
	handler http.Handler
}

func NewOpenAPIHandler() *OpenAPIHandler {
	return &OpenAPIHandler{
		handler: httpSwagger.Handler(
			httpSwagger.URL("/docs/doc.json"),
		),
	}
}

func (h *OpenAPIHandler) ServeOpenAPIUI(
	w http.ResponseWriter,
	r *http.Request,
) {
	h.handler.ServeHTTP(w, r)
}
