package v1

import (
	"github.com/gin-gonic/gin"

	"github.com/hieunguyendinhquoc98/go-shorten-url/internal/controller/http/v1/models"
	"github.com/hieunguyendinhquoc98/go-shorten-url/pkg/http"
	"github.com/hieunguyendinhquoc98/go-shorten-url/pkg/logx"
)

func (s Server) Decode(context *gin.Context) {
	var req *models.DecodeRequest
	if err := context.ShouldBindJSON(&req); err != nil {
		logx.Errorf("api: request failed on err: %v", err.Error())
		http.BadRequest(context, err.Error())
		return
	}
	if !req.IsValid() {
		http.BadRequest(context, "invalid url")
		return
	}
	resp, err := s.logic.Decode(context, req)
	if err != nil {
		logx.Errorf("api: Decode failed on err: %v", err.Error())
		http.ServerError(context)
		return
	}
	http.OK(context, resp)
}
