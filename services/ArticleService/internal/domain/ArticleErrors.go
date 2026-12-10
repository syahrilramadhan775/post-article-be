package domain

import "errors"

var (
	ErrArticleNotFound           = errors.New("article not found")
	ErrInvalidArticle            = errors.New("invalid article")
	ErrArticleTitleAlreadyExists = errors.New("article title already exists")
)

// ValidationError represents a domain validation failure for a specific field.
type ValidationError struct {
	Field   string
	Message string
}

func (validationError *ValidationError) Error() string {
	return validationError.Message
}

func (validationError *ValidationError) Unwrap() error {
	return ErrInvalidArticle
}
