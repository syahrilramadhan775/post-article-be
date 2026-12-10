package persistence

import (
	"github.com/example/backend-platform/services/ArticleService/internal/domain"
	"time"
)

type ArticleModel struct {
	ID          uint64    `gorm:"column:id;primaryKey;autoIncrement"`
	Title       string    `gorm:"column:title;size:200;not null"`
	Content     string    `gorm:"column:content;type:text;not null"`
	Category    string    `gorm:"column:category;size:100;not null"`
	Status      string    `gorm:"column:status;size:100;not null"`
	CreatedDate time.Time `gorm:"column:created_date;not null"`
	UpdatedDate time.Time `gorm:"column:updated_date;not null"`
}

func (ArticleModel) TableName() string { return "posts" }

func toDomainArticle(articleModel ArticleModel) domain.Article {
	return domain.Article{ID: articleModel.ID, Title: articleModel.Title, Content: articleModel.Content, Category: articleModel.Category, Status: domain.ArticleStatus(articleModel.Status), CreatedDate: articleModel.CreatedDate, UpdatedDate: articleModel.UpdatedDate}
}

func toArticleModel(article domain.Article) ArticleModel {
	return ArticleModel{ID: article.ID, Title: article.Title, Content: article.Content, Category: article.Category, Status: string(article.Status), CreatedDate: article.CreatedDate, UpdatedDate: article.UpdatedDate}
}
