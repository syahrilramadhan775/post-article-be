package persistence

import (
	"context"
	"errors"
	"time"

	"github.com/example/backend-platform/services/ArticleService/internal/domain"
	"gorm.io/gorm"
)

type GormArticleRepository struct{ databaseConnection *gorm.DB }

func NewGormArticleRepository(databaseConnection *gorm.DB) *GormArticleRepository {
	return &GormArticleRepository{databaseConnection: databaseConnection}
}

func (repository *GormArticleRepository) Create(ctx context.Context, article *domain.Article) error {
	currentTime := time.Now().UTC()
	article.CreatedDate, article.UpdatedDate = currentTime, currentTime
	articleModel := toArticleModel(*article)
	if databaseError := repository.databaseConnection.WithContext(ctx).Create(&articleModel).Error; databaseError != nil {
		return databaseError
	}
	article.ID = articleModel.ID
	return nil
}

func (repository *GormArticleRepository) FindByID(ctx context.Context, articleID uint64) (*domain.Article, error) {
	var articleModel ArticleModel
	databaseError := repository.databaseConnection.WithContext(ctx).First(&articleModel, articleID).Error
	if errors.Is(databaseError, gorm.ErrRecordNotFound) {
		return nil, domain.ErrArticleNotFound
	}
	if databaseError != nil {
		return nil, databaseError
	}
	article := toDomainArticle(articleModel)
	return &article, nil
}

func (repository *GormArticleRepository) FindAll(ctx context.Context, limit int, offset int) ([]domain.Article, int64, error) {
	var articleModels []ArticleModel
	var totalArticles int64
	databaseQuery := repository.databaseConnection.WithContext(ctx).Model(&ArticleModel{})
	if databaseError := databaseQuery.Count(&totalArticles).Error; databaseError != nil {
		return nil, 0, databaseError
	}
	if databaseError := databaseQuery.Order("id DESC").Limit(limit).Offset(offset).Find(&articleModels).Error; databaseError != nil {
		return nil, 0, databaseError
	}
	articles := make([]domain.Article, 0, len(articleModels))
	for _, articleModel := range articleModels {
		articles = append(articles, toDomainArticle(articleModel))
	}
	return articles, totalArticles, nil
}

func (repository *GormArticleRepository) ExistsByTitle(
	ctx context.Context,
	title string,
) (bool, error) {
	var total int64

	databaseError := repository.databaseConnection.
		WithContext(ctx).
		Model(&ArticleModel{}).
		Where("title = ?", title).
		Count(&total).Error

	if databaseError != nil {
		return false, databaseError
	}

	return total > 0, nil
}

func (repository *GormArticleRepository) ExistsByTitleExceptID(
	ctx context.Context,
	title string,
	articleID uint64,
) (bool, error) {
	var total int64

	databaseError := repository.databaseConnection.
		WithContext(ctx).
		Model(&ArticleModel{}).
		Where("title = ? AND id <> ?", title, articleID).
		Count(&total).Error

	if databaseError != nil {
		return false, databaseError
	}

	return total > 0, nil
}

func (repository *GormArticleRepository) Update(ctx context.Context, article *domain.Article) error {
	var existingArticle ArticleModel
	databaseConnection := repository.databaseConnection.WithContext(ctx)
	if databaseError := databaseConnection.First(&existingArticle, article.ID).Error; errors.Is(databaseError, gorm.ErrRecordNotFound) {
		return domain.ErrArticleNotFound
	} else if databaseError != nil {
		return databaseError
	}
	updatedFields := map[string]interface{}{"title": article.Title, "content": article.Content, "category": article.Category, "status": string(article.Status), "updated_date": time.Now().UTC()}
	if databaseError := databaseConnection.Model(&ArticleModel{}).Where("id = ?", article.ID).Updates(updatedFields).Error; databaseError != nil {
		return databaseError
	}
	return nil
}

func (repository *GormArticleRepository) UpdateStatus(ctx context.Context, articleID uint64, status domain.ArticleStatus) error {
	databaseConnection := repository.databaseConnection.WithContext(ctx)
	updateResult := databaseConnection.Model(&ArticleModel{}).
		Where("id = ?", articleID).
		Updates(map[string]interface{}{
			"status":       string(status),
			"updated_date": time.Now().UTC(),
		})
	if updateResult.Error != nil {
		return updateResult.Error
	}

	if updateResult.RowsAffected == 0 {
		var existingArticle ArticleModel
		lookupError := databaseConnection.Select("id").First(&existingArticle, articleID).Error
		if errors.Is(lookupError, gorm.ErrRecordNotFound) {
			return domain.ErrArticleNotFound
		}
		if lookupError != nil {
			return lookupError
		}
	}

	return nil
}

func (repository *GormArticleRepository) Delete(ctx context.Context, articleID uint64) error {
	deleteResult := repository.databaseConnection.WithContext(ctx).Delete(&ArticleModel{}, articleID)
	if deleteResult.Error != nil {
		return deleteResult.Error
	}
	if deleteResult.RowsAffected == 0 {
		return domain.ErrArticleNotFound
	}
	return nil
}
