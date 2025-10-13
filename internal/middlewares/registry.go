package middlewares

import (
	"github.com/itsramaa/sihuni-go-auth/pkg/logger"
)

type Registry struct {
	JWTAuth   *JWTAuthMiddleware
	RateLimit *RateLimitMiddleware
}

type Deps struct {
	JWTSecret    string
	MaxRateLimit int
	Logger       *logger.Logger
}

func NewRegistry(deps Deps) *Registry {
	return &Registry{
		JWTAuth:   NewJWTAuthMiddleware(deps.JWTSecret),
		RateLimit: NewRateLimitMiddleware(deps.MaxRateLimit, deps.Logger),
	}
}
