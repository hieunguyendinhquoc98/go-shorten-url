package http

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func OK(context *gin.Context, body any) {
	context.JSON(http.StatusOK, body)
}

func ServerError(context *gin.Context) {
	context.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
		"message": http.StatusText(http.StatusInternalServerError),
	})
}

func BadRequest(context *gin.Context, message string) {
	handler := gin.H{"message": http.StatusText(http.StatusBadRequest)}
	if len(message) > 0 {
		handler = gin.H{
			"message": message,
		}
	}
	context.AbortWithStatusJSON(http.StatusBadRequest, handler)
}

func Unauthorized(context *gin.Context) {
	context.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"message": http.StatusText(http.StatusUnauthorized)})
}

func TooManyRequests(context *gin.Context) {
	context.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{"message": http.StatusText(http.StatusTooManyRequests)})
}

func NotFound(context *gin.Context) {
	context.AbortWithStatusJSON(http.StatusNotFound, gin.H{"message": http.StatusText(http.StatusNotFound)})
}
