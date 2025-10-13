package app

import (
	"github.com/itsramaa/sihuni-go-auth/internal/services"
)

type ServiceBuilder struct {
	Deps AppDeps
	Repo AppRepositories
}

type AppServices struct {
	AuthService *services.AuthService
}

func (b *ServiceBuilder) Build() AppServices {
	authService := services.NewAuthService(b.Repo.AuthRepository, b.Deps.Logger)
	return AppServices{
		AuthService: authService,
	}
}
