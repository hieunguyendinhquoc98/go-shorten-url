package middleware

import (
	"github.com/gin-gonic/gin"

	"github.com/gin-contrib/cors"
)

func AllowCORSHandler() gin.HandlerFunc {
	config := cors.DefaultConfig()
	config.AllowAllOrigins = true
	config.AllowCredentials = true
	config.AllowHeaders = []string{"Origin", "Content-Length", "Content-Type", "UserId", "Role"}
	return cors.New(config)
}
