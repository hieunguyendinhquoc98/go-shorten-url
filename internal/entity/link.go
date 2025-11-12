package entity

import "time"

type Link struct {
	ID          string
	OriginalURL string
	CreatedAt   time.Time
}
