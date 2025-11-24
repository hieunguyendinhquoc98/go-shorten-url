package v1

import (
	"net/http"

	"github.com/redis/go-redis/v9"

	"github.com/gin-gonic/gin"
	swaggerfiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	"github.com/hieunguyendinhquoc98/go-shorten-url/config"
	"github.com/hieunguyendinhquoc98/go-shorten-url/docs"
	"github.com/hieunguyendinhquoc98/go-shorten-url/internal/controller/http/middleware"
	"github.com/hieunguyendinhquoc98/go-shorten-url/internal/logic"
)

type Server struct {
	*gin.Engine
	logic logic.Logic
}

type Dependencies struct {
	Logic logic.Logic
	Cache *redis.Client
}

func NewServer(deps *Dependencies) *Server {
	gin.SetMode(config.GetGinMode())
	r := gin.New()
	r.Use(middleware.AllowCORSHandler(), gin.Recovery())
	if !config.IsProdEnv() {
		r.Use(gin.Logger())
	}
	// swagger config
	docs.SwaggerInfo.BasePath = "/api/v1"

	s := &Server{
		Engine: r,
		logic:  deps.Logic,
	}

	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerfiles.Handler))
	r.GET("/:id", s.Redirect)
	r.Use(middleware.NewLimiter(deps.Cache))
	v1 := r.Group("/api/v1")
	{
		v1.GET("/health", s.HealthCheck)
		v1.POST("/encode", s.Encode)
		v1.POST("/decode", s.Decode)
	}

	return s
}

//	@BasePath	/api/v1

// HealthCheck godoc
//
//	@Summary	check health
//	@Schemes
//	@Description	call to check the health of the api
//	@Tags			health
//	@Accept			json
//	@Produce		json
//	@Success		200	{string}	OK
//	@Router			/health [get]
func (s Server) HealthCheck(context *gin.Context) {
	context.JSON(http.StatusOK, gin.H{"message": "OK"})
}
