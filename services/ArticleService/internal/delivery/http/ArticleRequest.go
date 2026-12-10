package httpdelivery

import "github.com/example/backend-platform/services/ArticleService/internal/domain"

type articleRequest struct {
	Title    string               `json:"title" binding:"required"`
	Content  string               `json:"content" binding:"required"`
	Category string               `json:"category" binding:"required"`
	Status   domain.ArticleStatus `json:"status" binding:"required"`
}

type updateArticleStatusRequest struct {
	Status domain.ArticleStatus `json:"status" binding:"required"`
}
