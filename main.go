package main

import (
	"os"

	"github.com/itsramaa/sihuni-go-auth/cmd/app"
	"github.com/itsramaa/sihuni-go-auth/pkg/logger"
)

func main() {
	// Initialize logger
	log := logger.DefaultLogger()

	// Init App Dependencies
	appDeps, err := app.SetupAppDeps(log)
	if err != nil {
		log.Error("Failed to setup app dependencies", "error", err)
		os.Exit(1)
	}

	// Init App Repositories
	repositories := app.SetupRepositories(appDeps.DB)

	// Init App Services
	serviceBuilder := app.ServiceBuilder{
		Deps: appDeps,
		Repo: repositories,
	}

	services := serviceBuilder.Build()

	// Init App Handlers
	handlers := app.SetupHandlers(appDeps, services)

	// Init App Routes
	app.SetupRoutes(appDeps, handlers)

	server := app.CreateHTTPServer(appDeps.Router)

	// Start server in a goroutine
	go app.StartServer(server, log)

	select {}
}
