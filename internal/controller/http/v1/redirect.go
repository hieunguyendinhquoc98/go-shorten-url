package v1

import (
	"github.com/gin-gonic/gin"

	"github.com/hieunguyendinhquoc98/go-shorten-url/internal/controller/http/v1/models"
	"github.com/hieunguyendinhquoc98/go-shorten-url/pkg/http"
)

// Redirect godoc
//
//	@Summary		Redirect to original URL
//	@Description	Redirects the user agent to the original long URL based on slug.
//	@Tags			redirect
//	@Param			id	path	string	true	"Slug ID"
//	@Success		302	"Found"
//	@Failure		400	{string}	string	"Invalid slug"
//	@Failure		404	{string}	string	"Not found"
//	@Router			/{id} [get]
func (s Server) Redirect(context *gin.Context) {
	id := context.Param("id")
	req := &models.DecodeRequest{URL: models.BuildShortURL(id)}
	if !req.IsValid() {
		http.NotFound(context)
		return
	}
	target, err := s.logic.Decode(context, &models.DecodeRequest{URL: id})
	if err != nil {
		http.BadRequest(context, "invalid url")
		return
	}
	if target == nil || len(target.OriginalURL) == 0 {
		http.NotFound(context)
		return
	}
	context.Redirect(302, target.OriginalURL)
}
