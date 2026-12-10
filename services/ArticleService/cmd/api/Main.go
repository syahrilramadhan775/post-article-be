package main

import (
	"log"
	"net/http"
	"time"

	"github.com/example/backend-platform/services/ArticleService/internal/bootstrap"
	"github.com/example/backend-platform/services/ArticleService/internal/infrastructure/config"
)

func main() {
	applicationConfig := config.LoadConfig()
	httpRouter, bootstrapError := bootstrap.BuildHTTPServer(applicationConfig)
	if bootstrapError != nil {
		log.Fatalf("failed to initialize application: %v", bootstrapError)
	}
	httpServer := &http.Server{Addr: ":" + applicationConfig.HTTPPort, Handler: httpRouter, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 30 * time.Second, IdleTimeout: 60 * time.Second}
	log.Printf("article service listening on :%s using %s", applicationConfig.HTTPPort, applicationConfig.DatabaseDriver)
	if serverError := httpServer.ListenAndServe(); serverError != nil && serverError != http.ErrServerClosed {
		log.Fatalf("HTTP server stopped: %v", serverError)
	}
}
