package httpdelivery

import (
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

func writeBindingError(context *gin.Context, bindingError error) {
	var validationErrors validator.ValidationErrors

	if errors.As(bindingError, &validationErrors) {
		fieldError := validationErrors[0]

		message := getBindingErrorMessage(
			fieldError.Field(),
			fieldError.Tag(),
		)

		writeErrorResponse(
			context,
			http.StatusBadRequest,
			message,
		)
		return
	}

	writeErrorResponse(
		context,
		http.StatusBadRequest,
		"invalid request body",
	)
}

func getBindingErrorMessage(field string, tag string) string {
	switch field {
	case "Title":
		if tag == "required" {
			return "title is required"
		}
	case "Content":
		if tag == "required" {
			return "content is required"
		}
	case "Category":
		if tag == "required" {
			return "category is required"
		}
	case "Status":
		if tag == "required" {
			return "status is required"
		}
	}

	return strings.ToLower(field) + " is invalid"
}
