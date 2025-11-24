package models

import (
	"fmt"
	"regexp"
	"strings"
	"sync"

	"github.com/hieunguyendinhquoc98/go-shorten-url/config"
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

func (r *DecodeRequest) IsValid() bool {
	if r == nil {
		return false
	}
	return slugPattern().MatchString(r.URL)
}

var (
	baseURLOnce         sync.Once
	normalizedBaseURL   string
	once                sync.Once
	compiledSlugPattern *regexp.Regexp
)

func slugPattern() *regexp.Regexp {
	once.Do(func() {
		compiledSlugPattern = regexp.MustCompile(fmt.Sprintf("^%s([0-9A-Za-z]{%d})$", regexp.QuoteMeta(baseURL()), config.Values.SlugLength))
	})
	return compiledSlugPattern
}

func baseURL() string {
	baseURLOnce.Do(func() {
		normalizedBaseURL = config.Values.BaseURL
		if !strings.HasSuffix(normalizedBaseURL, "/") {
			normalizedBaseURL += "/"
		}
	})
	return normalizedBaseURL
}

func BuildShortURL(id string) string {
	return baseURL() + id
}

type DecodeResponse struct {
	OriginalURL string `json:"originalURL"`
}
