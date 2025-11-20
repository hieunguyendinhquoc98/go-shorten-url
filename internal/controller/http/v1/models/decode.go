package models

import (
	"github.com/hieunguyendinhquoc98/go-shorten-url/config"
	"strings"
)

type DecodeRequest struct {
	URL string `json:"url,omitempty"`
}

func (r *DecodeRequest) GetID() string {
	if r != nil {
		return strings.TrimPrefix(r.URL, config.Values.BaseURL)
	}
	return ""
}

type DecodeResponse struct {
	OriginalURL string `json:"originalURL"`
}
