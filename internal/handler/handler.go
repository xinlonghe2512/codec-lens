package handler

import (
	"github.com/xinlonghe2512/codec-lens/internal/server"
	"github.com/xinlonghe2512/codec-lens/internal/service"
)

type Handlers struct {
	OpenAPI *OpenAPIHandler
}

func NewHandlers(s *server.Server, services *service.Services) *Handlers {
	return &Handlers{
		OpenAPI: NewOpenAPIHandler(s),
	}
}
