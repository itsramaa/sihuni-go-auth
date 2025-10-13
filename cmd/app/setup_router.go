package app

import (
	helmet "github.com/danielkov/gin-helmet/ginhelmet"
	"github.com/gin-contrib/cors"
	"github.com/gin-contrib/gzip"
	"github.com/gin-gonic/gin"
	"github.com/itsramaa/sihuni-go-auth/config"
	"github.com/itsramaa/sihuni-go-auth/internal/routes"
)

func SetupRouter() *gin.Engine {
	router := gin.Default()

	if config.AppEnv == "production" && !config.AppDebug {
		gin.SetMode(gin.ReleaseMode)
	} else {
		gin.SetMode(gin.DebugMode)
	}

	// Initialize all middleware here
	router.Use(helmet.Default())
	router.Use(gzip.Gzip(gzip.BestCompression))
	router.Use(cors.New(cors.Config{
		AllowAllOrigins: true,
		AllowMethods:    []string{"GET", "POST", "DELETE", "PATCH", "PUT", "OPTIONS"},
		AllowHeaders:    []string{"Content-Type", "Authorization", "Accept-Encoding"},
	}))

	return router
}

func SetupRoutes(deps AppDeps, handlers AppHandlers) {
	// Create a router group for API routes
	apiRoutes := deps.Router.Group("/api/v1")

	// Setup authentication routes
	routes.SetupAuthRoutes(apiRoutes, handlers.AuthHandler, deps.Middleware)
}
