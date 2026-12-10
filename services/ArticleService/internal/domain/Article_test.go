package domain

import (
	"errors"
	"testing"
)

func validArticle() Article {
	return Article{
		Title:    "A sufficiently long article title",
		Content:  "This article content is deliberately longer than two hundred characters. It describes why business rules should remain independent from persistence details and why adapters make a service easier to maintain, test, and extend across different database engines.",
		Category: "Engineering",
		Status:   ArticleStatusPublish,
	}
}

func TestArticleValidateAcceptsValidArticle(t *testing.T) {
	if validationError := validArticle().Validate(); validationError != nil {
		t.Fatalf("expected valid article, got error: %v", validationError)
	}
}

func TestArticleValidateRejectsShortTitle(t *testing.T) {
	article := validArticle()
	article.Title = "Too short"

	assertInvalidArticle(t, article.Validate())
}

func TestArticleValidateRejectsShortContent(t *testing.T) {
	article := validArticle()
	article.Content = "Too short"

	assertInvalidArticle(t, article.Validate())
}

func TestArticleValidateRejectsShortCategory(t *testing.T) {
	article := validArticle()
	article.Category = "IT"

	assertInvalidArticle(t, article.Validate())
}

func TestArticleValidateRejectsUnknownStatus(t *testing.T) {
	article := validArticle()
	article.Status = "archived"

	assertInvalidArticle(t, article.Validate())
}

func TestArticleStatusValidateAcceptsSupportedStatuses(t *testing.T) {
	statuses := []ArticleStatus{
		ArticleStatusPublish,
		ArticleStatusDraft,
		ArticleStatusThrash,
	}

	for _, status := range statuses {
		if validationError := status.Validate(); validationError != nil {
			t.Errorf("expected status %q to be valid, got: %v", status, validationError)
		}
	}
}

func assertInvalidArticle(t *testing.T, validationError error) {
	t.Helper()
	if validationError == nil {
		t.Fatal("expected validation error")
	}
	if !errors.Is(validationError, ErrInvalidArticle) {
		t.Fatalf("expected error to match ErrInvalidArticle, got: %v", validationError)
	}
}
