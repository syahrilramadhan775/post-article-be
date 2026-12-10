package application

import (
	"context"
	"errors"
	"testing"

	"github.com/example/backend-platform/services/ArticleService/internal/domain"
)

type articleRepositoryStub struct {
	updateStatusCalled bool
	updatedArticleID   uint64
	updatedStatus      domain.ArticleStatus
	updateStatusError  error
}

func (repository *articleRepositoryStub) Create(context.Context, *domain.Article) error {
	return nil
}

func (repository *articleRepositoryStub) FindByID(context.Context, uint64) (*domain.Article, error) {
	return nil, nil
}

func (repository *articleRepositoryStub) FindAll(context.Context, int, int) ([]domain.Article, int64, error) {
	return nil, 0, nil
}

func (repository *articleRepositoryStub) Update(context.Context, *domain.Article) error {
	return nil
}

func (repository *articleRepositoryStub) UpdateStatus(_ context.Context, articleID uint64, status domain.ArticleStatus) error {
	repository.updateStatusCalled = true
	repository.updatedArticleID = articleID
	repository.updatedStatus = status
	return repository.updateStatusError
}

func (repository *articleRepositoryStub) Delete(context.Context, uint64) error {
	return nil
}

func TestUpdateArticleStatusDelegatesOnlyStatusUpdate(t *testing.T) {
	repository := &articleRepositoryStub{}
	service := NewArticleService(repository)

	const articleID uint64 = 42
	if updateError := service.UpdateArticleStatus(context.Background(), articleID, domain.ArticleStatusDraft); updateError != nil {
		t.Fatalf("expected status update to succeed, got: %v", updateError)
	}

	if !repository.updateStatusCalled {
		t.Fatal("expected repository UpdateStatus to be called")
	}
	if repository.updatedArticleID != articleID {
		t.Fatalf("expected article ID %d, got %d", articleID, repository.updatedArticleID)
	}
	if repository.updatedStatus != domain.ArticleStatusDraft {
		t.Fatalf("expected status %q, got %q", domain.ArticleStatusDraft, repository.updatedStatus)
	}
}

func TestUpdateArticleStatusRejectsInvalidStatusBeforeRepository(t *testing.T) {
	repository := &articleRepositoryStub{}
	service := NewArticleService(repository)

	updateError := service.UpdateArticleStatus(context.Background(), 42, "archived")
	if !errors.Is(updateError, domain.ErrInvalidArticle) {
		t.Fatalf("expected ErrInvalidArticle, got: %v", updateError)
	}
	if repository.updateStatusCalled {
		t.Fatal("repository must not be called for an invalid status")
	}
}

func TestUpdateArticleStatusReturnsRepositoryError(t *testing.T) {
	expectedError := errors.New("database unavailable")
	repository := &articleRepositoryStub{updateStatusError: expectedError}
	service := NewArticleService(repository)

	updateError := service.UpdateArticleStatus(context.Background(), 42, domain.ArticleStatusPublish)
	if !errors.Is(updateError, expectedError) {
		t.Fatalf("expected repository error %v, got %v", expectedError, updateError)
	}
}
