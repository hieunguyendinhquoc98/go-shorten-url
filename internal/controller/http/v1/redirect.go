package v1

import (
	"github.com/gin-gonic/gin"

	"github.com/hieunguyendinhquoc98/go-shorten-url/internal/controller/http/v1/models"
	"github.com/hieunguyendinhquoc98/go-shorten-url/pkg/http"
)

func (s Server) Redirect(context *gin.Context) {
	id := context.Param("id")
	if id == "encode" || id == "decode" {
		http.OK(context, "OK")
		return
	}
	target, err := s.logic.Decode(context, &models.DecodeRequest{URL: id})
	if err != nil {
		http.BadRequest(context, "invalid url")
		return
	}
	context.Redirect(302, target.OriginalURL)
}
