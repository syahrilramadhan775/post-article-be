package domain

import "context"

type ArticleRepository interface {
	Create(ctx context.Context, article *Article) error
	FindByID(ctx context.Context, articleID uint64) (*Article, error)
	FindAll(ctx context.Context, limit int, offset int) ([]Article, int64, error)
	Update(ctx context.Context, article *Article) error
	UpdateStatus(ctx context.Context, articleID uint64, status ArticleStatus) error
	Delete(ctx context.Context, articleID uint64) error

	ExistsByTitle(ctx context.Context, title string) (bool, error)
	ExistsByTitleExceptID(ctx context.Context, title string, articleID uint64) (bool, error)
}
