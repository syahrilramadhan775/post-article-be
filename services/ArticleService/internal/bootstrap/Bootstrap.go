package bootstrap

import (
	"github.com/example/backend-platform/services/ArticleService/internal/application"
	httpdelivery "github.com/example/backend-platform/services/ArticleService/internal/delivery/http"
	"github.com/example/backend-platform/services/ArticleService/internal/infrastructure/config"
	"github.com/example/backend-platform/services/ArticleService/internal/infrastructure/persistence"
	"github.com/gin-gonic/gin"
)

func BuildHTTPServer(applicationConfig config.Config) (*gin.Engine, error) {
	databaseConnection, databaseError := persistence.OpenDatabaseConnection(applicationConfig)
	if databaseError != nil {
		return nil, databaseError
	}
	sqlDatabase, sqlDatabaseError := databaseConnection.DB()
	if sqlDatabaseError != nil {
		return nil, sqlDatabaseError
	}
	if pingError := sqlDatabase.Ping(); pingError != nil {
		return nil, pingError
	}
	articleRepository := persistence.NewGormArticleRepository(databaseConnection)
	articleService := application.NewArticleService(articleRepository)
	articleHandler := httpdelivery.NewArticleHandler(articleService)
	return httpdelivery.NewRouter(articleHandler), nil
}
