package entity

import (
	"fmt"
	"time"

	"github.com/hieunguyendinhquoc98/go-shorten-url/config"
)

type Link struct {
	ID        string
	URL       string
	CreatedAt time.Time
}

func (l Link) GetID() string {
	return l.ID
}

func (l Link) GetURL() string {
	return l.URL
}

func (l Link) GetShortURL() string {
	return fmt.Sprintf("%s%s", config.Values.BaseURL, l.GetID())
}
