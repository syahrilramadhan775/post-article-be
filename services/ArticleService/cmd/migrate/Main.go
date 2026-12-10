package main

import (
	"log"

	"github.com/example/backend-platform/services/ArticleService/internal/infrastructure/config"
	"github.com/example/backend-platform/services/ArticleService/internal/infrastructure/persistence"
)

func main() {
	applicationConfig := config.LoadConfig()
	databaseConnection, connectionError := persistence.OpenDatabaseConnection(applicationConfig)
	if connectionError != nil {
		log.Fatalf("failed to connect database: %v", connectionError)
	}

	if migrationError := databaseConnection.AutoMigrate(&persistence.ArticleModel{}); migrationError != nil {
		log.Fatalf("failed to migrate %s database: %v", applicationConfig.DatabaseDriver, migrationError)
	}

	log.Printf("database migration completed using %s", applicationConfig.DatabaseDriver)
}
