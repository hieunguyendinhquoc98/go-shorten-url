package v1

import (
	"github.com/gin-gonic/gin"

	"github.com/hieunguyendinhquoc98/go-shorten-url/internal/controller/http/v1/models"
	"github.com/hieunguyendinhquoc98/go-shorten-url/pkg/http"
	"github.com/hieunguyendinhquoc98/go-shorten-url/pkg/logx"
)

// Encode godoc
//
//	@Summary		Shorten a URL
//	@Description	Accepts a long URL and returns a shortened slug + full short URL.
//	@Tags			encode
//	@Accept			json
//	@Produce		json
//	@Param			request	body		models.EncodeRequest	true	"Encode payload"
//	@Success		200		{object}	models.EncodeResponse
//	@Failure		400		{object}	map[string]string	"Bad request"
//	@Failure		500		{object}	map[string]string	"Internal server error"
//	@Router			/api/v1/encode [post]
func (s Server) Encode(context *gin.Context) {
	var req *models.EncodeRequest
	if err := context.ShouldBindJSON(&req); err != nil {
		logx.Errorf("api: request failed on err: %v", err.Error())
		http.BadRequest(context, err.Error())
		return
	}
	resp, err := s.logic.Encode(context, req)
	if err != nil {
		logx.Errorf("api: Encode failed on err: %v", err.Error())
		http.ServerError(context)
		return
	}
	http.OK(context, resp)
}
