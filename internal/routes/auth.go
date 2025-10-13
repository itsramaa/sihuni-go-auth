package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/itsramaa/sihuni-go-auth/internal/handlers"
	"github.com/itsramaa/sihuni-go-auth/internal/middlewares"
)

// SetupAuthRoutes sets up authentication-related routes
func SetupAuthRoutes(
	rg *gin.RouterGroup,
	authHandler *handlers.AuthHandler,
	mw *middlewares.Registry,
) {
	// Public authentication routes with rate limiting
	authRoutes := rg.Group("/auth")
	{
		// Apply rate limiting to public routes
		authRoutes.POST("/register", mw.RateLimit.Limit(), authHandler.Register)
		authRoutes.POST("/login", mw.RateLimit.Limit(), authHandler.Login)
		authRoutes.POST("/reset-password", mw.RateLimit.Limit(), authHandler.ResetPassword)
		authRoutes.POST("/refresh-token", mw.RateLimit.Limit(), authHandler.RefreshToken)
	}

	// Protected routes with JWT authentication
	protectedRoutes := rg.Group("/auth")
	{
		// Apply JWT verification and rate limiting
		protectedRoutes.Use(mw.JWTAuth.VerifyJWT())
		protectedRoutes.Use(mw.RateLimit.Limit())

		// Current user profile
		protectedRoutes.GET("/me", authHandler.GetByMe)

		// Logout route
		protectedRoutes.POST("/logout", authHandler.Logout)

		// Get user by ID (potentially restricted to admin/manager)
		protectedRoutes.GET("/users/:id", authHandler.GetByID)

		// Uncomment and configure MFA routes as needed
		// protectedRoutes.POST("/mfa/setup", authHandler.MultiFactorSetup)
	}
}
