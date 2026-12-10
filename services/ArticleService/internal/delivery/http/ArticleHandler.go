package httpdelivery

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/example/backend-platform/services/ArticleService/internal/application"
	"github.com/example/backend-platform/services/ArticleService/internal/domain"
	"github.com/gin-gonic/gin"
)

type ArticleHandler struct{ articleService *application.ArticleService }

func NewArticleHandler(articleService *application.ArticleService) *ArticleHandler {
	return &ArticleHandler{articleService: articleService}
}

func (handler *ArticleHandler) CreateArticle(context *gin.Context) {
	var articleRequestBody articleRequest
	// if bindingError := context.ShouldBindJSON(&articleRequestBody); bindingError != nil {
	// 	writeErrorResponse(context, http.StatusBadRequest, bindingError.Error())
	// 	return
	// }
	if bindingError := context.ShouldBindJSON(&articleRequestBody); bindingError != nil {
		writeBindingError(context, bindingError)
		return
	}
	article := domain.Article{Title: articleRequestBody.Title, Content: articleRequestBody.Content, Category: articleRequestBody.Category, Status: articleRequestBody.Status}
	if serviceError := handler.articleService.CreateArticle(context.Request.Context(), &article); serviceError != nil {
		writeServiceError(context, serviceError)
		return
	}
	context.JSON(http.StatusCreated, gin.H{"data": article})
}

func (handler *ArticleHandler) ListArticles(context *gin.Context) {
	limit, limitError := strconv.Atoi(context.DefaultQuery("limit", "10"))
	offset, offsetError := strconv.Atoi(context.DefaultQuery("offset", "0"))
	if limitError != nil || offsetError != nil || limit < 1 || limit > 100 || offset < 0 {
		writeErrorResponse(context, http.StatusBadRequest, "limit must be 1-100 and offset must be zero or greater")
		return
	}
	articles, totalArticles, serviceError := handler.articleService.ListArticles(context.Request.Context(), limit, offset)
	if serviceError != nil {
		writeServiceError(context, serviceError)
		return
	}
	context.JSON(http.StatusOK, gin.H{"data": articles, "pagination": gin.H{"limit": limit, "offset": offset, "total": totalArticles}})
}

func (handler *ArticleHandler) GetArticle(context *gin.Context) {
	articleID, validID := parseArticleID(context)
	if !validID {
		return
	}
	article, serviceError := handler.articleService.GetArticle(context.Request.Context(), articleID)
	if serviceError != nil {
		writeServiceError(context, serviceError)
		return
	}
	context.JSON(http.StatusOK, gin.H{"data": article})
}

func (handler *ArticleHandler) UpdateArticle(context *gin.Context) {
	articleID, validID := parseArticleID(context)
	if !validID {
		return
	}
	var articleRequestBody articleRequest
	// if bindingError := context.ShouldBindJSON(&articleRequestBody); bindingError != nil {
	// 	writeErrorResponse(context, http.StatusBadRequest, bindingError.Error())
	// 	return
	// }
	if bindingError := context.ShouldBindJSON(&articleRequestBody); bindingError != nil {
		writeBindingError(context, bindingError)
		return
	}
	article := &domain.Article{Title: articleRequestBody.Title, Content: articleRequestBody.Content, Category: articleRequestBody.Category, Status: articleRequestBody.Status}
	if serviceError := handler.articleService.UpdateArticle(context.Request.Context(), articleID, article); serviceError != nil {
		writeServiceError(context, serviceError)
		return
	}
	context.JSON(http.StatusOK, gin.H{"message": "article updated successfully"})
}

func (handler *ArticleHandler) UpdateArticleStatus(context *gin.Context) {
	articleID, validID := parseArticleID(context)
	if !validID {
		return
	}

	var request updateArticleStatusRequest
	// if bindingError := context.ShouldBindJSON(&request); bindingError != nil {
	// 	writeErrorResponse(context, http.StatusBadRequest, bindingError.Error())
	// 	return
	// }

	if bindingError := context.ShouldBindJSON(&request); bindingError != nil {
		writeBindingError(context, bindingError)
		return
	}

	if serviceError := handler.articleService.UpdateArticleStatus(
		context.Request.Context(),
		articleID,
		request.Status,
	); serviceError != nil {
		writeServiceError(context, serviceError)
		return
	}

	context.JSON(http.StatusOK, gin.H{"message": "article status updated successfully"})
}

func (handler *ArticleHandler) DeleteArticle(context *gin.Context) {
	articleID, validID := parseArticleID(context)
	if !validID {
		return
	}
	if serviceError := handler.articleService.DeleteArticle(context.Request.Context(), articleID); serviceError != nil {
		writeServiceError(context, serviceError)
		return
	}
	context.JSON(http.StatusOK, gin.H{"message": "article deleted successfully"})
}

func parseArticleID(context *gin.Context) (uint64, bool) {
	articleID, parseError := strconv.ParseUint(context.Param("id"), 10, 64)
	if parseError != nil || articleID == 0 {
		writeErrorResponse(context, http.StatusBadRequest, "id must be a positive integer")
		return 0, false
	}
	return articleID, true
}

func writeServiceError(context *gin.Context, serviceError error) {
	if errors.Is(serviceError, domain.ErrArticleNotFound) {
		writeErrorResponse(context, http.StatusNotFound, "article not found")
		return
	}
	if errors.Is(serviceError, domain.ErrArticleTitleAlreadyExists) {
		writeErrorResponse(context, http.StatusConflict, "article title already exists")
		return
	}
	if errors.Is(serviceError, domain.ErrInvalidArticle) {
		writeErrorResponse(context, http.StatusUnprocessableEntity, serviceError.Error())
		return
	}
	writeErrorResponse(context, http.StatusInternalServerError, "internal server error")
}

func writeErrorResponse(context *gin.Context, statusCode int, message string) {
	context.JSON(statusCode, gin.H{"error": gin.H{"message": message}})
}
