package httpdelivery

import "github.com/gin-gonic/gin"

func NewRouter(articleHandler *ArticleHandler) *gin.Engine {
	router := gin.New()

	router.Use(
		gin.Logger(),
		gin.Recovery(),
	)

	router.GET("/health", func(context *gin.Context) {
		context.JSON(200, gin.H{
			"status":  "ok",
			"service": "article-service",
		})
	})

	// API Routes
	api := router.Group("/api")
	{
		api.POST("/articles", articleHandler.CreateArticle)
		api.GET("/articles", articleHandler.ListArticles)

		api.GET("/articles/:id", articleHandler.GetArticle)
		api.PUT("/articles/:id", articleHandler.UpdateArticle)
		api.PATCH("/articles/:id/status", articleHandler.UpdateArticleStatus)
		api.POST("/articles/:id", articleHandler.UpdateArticle)
		api.DELETE("/articles/:id", articleHandler.DeleteArticle)
	}

	return router
}
