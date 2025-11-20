package http

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func OK(context *gin.Context, body any) {
	context.JSON(http.StatusOK, body)
}

func ServerError(context *gin.Context) {
	context.JSON(http.StatusInternalServerError, gin.H{
		"message": http.StatusText(http.StatusInternalServerError),
	})
	context.Abort()
}

func BadRequest(context *gin.Context, message string) {
	handler := gin.H{"message": http.StatusText(http.StatusBadRequest)}
	if len(message) > 0 {
		handler = gin.H{
			"message": message,
		}
	}
	context.JSON(http.StatusBadRequest, handler)
	context.Abort()
}

func Unauthorized(context *gin.Context) {
	context.JSON(http.StatusUnauthorized, gin.H{"message": http.StatusText(http.StatusUnauthorized)})
	context.Abort()
}

func TooManyRequests(context *gin.Context) {
	context.JSON(http.StatusTooManyRequests, gin.H{"message": http.StatusText(http.StatusTooManyRequests)})
	context.Abort()
}
