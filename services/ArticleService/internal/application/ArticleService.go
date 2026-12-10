package application

import (
	"context"
	"strings"

	"github.com/example/backend-platform/services/ArticleService/internal/domain"
)

type ArticleService struct{ articleRepository domain.ArticleRepository }

func NewArticleService(articleRepository domain.ArticleRepository) *ArticleService {
	return &ArticleService{articleRepository: articleRepository}
}

func (service *ArticleService) CreateArticle(ctx context.Context, article *domain.Article) error {
	if validationError := article.Validate(); validationError != nil {
		return validationError
	}

	exists, repositoryError := service.articleRepository.ExistsByTitle(
		ctx,
		strings.TrimSpace(article.Title),
	)

	if repositoryError != nil {
		return repositoryError
	}

	if exists {
		return domain.ErrArticleTitleAlreadyExists
	}

	return service.articleRepository.Create(ctx, article)
}

func (service *ArticleService) GetArticle(ctx context.Context, articleID uint64) (*domain.Article, error) {
	return service.articleRepository.FindByID(ctx, articleID)
}

func (service *ArticleService) ListArticles(ctx context.Context, limit int, offset int) ([]domain.Article, int64, error) {
	if limit < 1 || limit > 100 {
		limit = 10
	}
	if offset < 0 {
		offset = 0
	}
	return service.articleRepository.FindAll(ctx, limit, offset)
}

func (service *ArticleService) UpdateArticle(ctx context.Context, articleID uint64, updatedArticle *domain.Article) error {
	if updatedArticle == nil {
		return domain.ErrInvalidArticle
	}

	article := *updatedArticle
	article.ID = articleID
	article.Title = strings.TrimSpace(article.Title)

	if validationError := article.Validate(); validationError != nil {
		return validationError
	}

	exists, repositoryError := service.articleRepository.ExistsByTitleExceptID(
		ctx,
		article.Title,
		articleID,
	)

	if repositoryError != nil {
		return repositoryError
	}

	if exists {
		return domain.ErrArticleTitleAlreadyExists
	}

	return service.articleRepository.Update(ctx, &article)
}

func (service *ArticleService) UpdateArticleStatus(ctx context.Context, articleID uint64, status domain.ArticleStatus) error {
	if validationError := status.Validate(); validationError != nil {
		return validationError
	}
	return service.articleRepository.UpdateStatus(ctx, articleID, status)
}

func (service *ArticleService) DeleteArticle(ctx context.Context, articleID uint64) error {
	return service.articleRepository.Delete(ctx, articleID)
}
