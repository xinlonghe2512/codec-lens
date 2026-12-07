package repository

import (
	"github.com/xinlonghe2512/codec-lens/internal/server"
)

type Repositories struct {
	User *UserRepository
}

func NewRepositories(s *server.Server) *Repositories {
	return &Repositories{
		User: NewUserRepository(s.Database),
	}
}
