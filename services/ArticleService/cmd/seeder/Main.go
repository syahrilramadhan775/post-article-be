package main

import (
	"context"
	"log"

	"github.com/example/backend-platform/services/ArticleService/internal/domain"
	"github.com/example/backend-platform/services/ArticleService/internal/infrastructure/config"
	"github.com/example/backend-platform/services/ArticleService/internal/infrastructure/persistence"
)

func main() {
	applicationConfig := config.LoadConfig()
	databaseConnection, databaseError := persistence.OpenDatabaseConnection(applicationConfig)
	if databaseError != nil {
		log.Fatalf("failed to connect database: %v", databaseError)
	}
	articleRepository := persistence.NewGormArticleRepository(databaseConnection)
	seedArticles := []domain.Article{
		{Title: "Building Maintainable Backend Services with Go", Content: "A maintainable backend starts with clear boundaries between business rules, application workflows, delivery mechanisms, and infrastructure. This separation keeps the core rules independent from HTTP frameworks and database vendors, making the service easier to test and evolve.", Category: "Engineering", Status: domain.ArticleStatusPublish},
		{Title: "Draft: Database Portability in Service Design", Content: "Database portability is achieved by depending on repository contracts rather than vendor-specific query behavior in business logic. Each persistence adapter translates domain operations into the dialect and capabilities of its selected database engine.", Category: "Architecture", Status: domain.ArticleStatusDraft},
	}
	existingArticles, _, lookupError := articleRepository.FindAll(context.Background(), 1000, 0)
	if lookupError != nil {
		log.Fatalf("failed to check existing articles: %v", lookupError)
	}
	existingTitles := make(map[string]bool, len(existingArticles))
	for _, existingArticle := range existingArticles {
		existingTitles[existingArticle.Title] = true
	}
	for _, seedArticle := range seedArticles {
		if existingTitles[seedArticle.Title] {
			continue
		}
		if createError := articleRepository.Create(context.Background(), &seedArticle); createError != nil {
			log.Fatalf("failed to seed article: %v", createError)
		}
	}
	log.Println("article seeder completed")
}
