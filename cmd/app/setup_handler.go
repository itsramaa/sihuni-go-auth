package app

import "github.com/itsramaa/sihuni-go-auth/internal/handlers"

type AppHandlers struct {
	AuthHandler *handlers.AuthHandler
}

func SetupHandlers(deps AppDeps, services AppServices) AppHandlers {
	return AppHandlers{
		AuthHandler: handlers.NewAuthHandler(deps.Config, services.AuthService, deps.Logger),
	}
}
