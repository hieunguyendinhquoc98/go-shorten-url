package entity

import (
	"github.com/hieunguyendinhquoc98/go-shorten-url/config"
	"testing"
)

func TestLink_GetShortURL(t *testing.T) {
	config.Values.BaseURL = "http://localhost:3000/"
	l := &Link{ID: "abc7777", URL: "https://x.com"}
	short := l.GetShortURL()
	if short != config.Values.BaseURL+"abc7777" {
		t.Fatalf("expected %sabc7777 got %s", config.Values.BaseURL, short)
	}
}

// New tests
func TestLink_GetURL(t *testing.T) {
	l := &Link{ID: "id1", URL: "https://example.org"}
	if l.GetURL() != "https://example.org" {
		t.Fatalf("expected https://example.org got %s", l.GetURL())
	}
}

func TestLink_GetURL_Empty(t *testing.T) {
	l := &Link{}
	if l.GetURL() != "" {
		t.Fatalf("expected empty string got %s", l.GetURL())
	}
}
