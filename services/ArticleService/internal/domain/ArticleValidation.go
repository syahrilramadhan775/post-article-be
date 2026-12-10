package domain

import (
	"strings"
	"unicode/utf8"
)

func (article Article) Validate() error {
	title := strings.TrimSpace(article.Title)
	titleLength := utf8.RuneCountInString(title)
	if titleLength < 20 || titleLength > 200 {
		return &ValidationError{
			Field:   "title",
			Message: "title must contain 20 to 200 characters",
		}
	}

	content := strings.TrimSpace(article.Content)
	if utf8.RuneCountInString(content) < 200 {
		return &ValidationError{
			Field:   "content",
			Message: "content must contain at least 200 characters",
		}
	}

	category := strings.TrimSpace(article.Category)
	categoryLength := utf8.RuneCountInString(category)
	if categoryLength < 3 || categoryLength > 100 {
		return &ValidationError{
			Field:   "category",
			Message: "category must contain 3 to 100 characters",
		}
	}

	return article.Status.Validate()
}

func (status ArticleStatus) Validate() error {
	if !status.IsValid() {
		return &ValidationError{
			Field:   "status",
			Message: "status must be publish, draft, or thrash",
		}
	}
	return nil
}
