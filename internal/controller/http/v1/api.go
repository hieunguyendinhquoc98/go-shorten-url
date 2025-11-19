package v1

import (
	"net/http"

	"github.com/hieunguyendinhquoc98/go-shorten-url/docs"

	"github.com/gin-gonic/gin"
	"github.com/hieunguyendinhquoc98/go-shorten-url/internal/controller/http/middleware"
	"github.com/hieunguyendinhquoc98/go-shorten-url/internal/logic"
	swaggerfiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

type Server struct {
	Gin *gin.Engine
}

type Dependencies struct {
	logic logic.Logic
}

func NewServer(deps *Dependencies) *Server {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	// middlewares
	r.Use(middleware.AllowCORSHandler())
	r.Use(gin.Recovery())
	// swagger config
	docs.SwaggerInfo.BasePath = "/api/v1"

	s := &Server{
		Gin: r,
	}

	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerfiles.Handler))
	clientAPI := r.Group("/api/v1")
	{
		clientAPI.GET("health", s.HealthCheck)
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
