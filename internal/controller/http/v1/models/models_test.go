package models

import (
	"github.com/hieunguyendinhquoc98/go-shorten-url/config"
	"testing"
)

func TestDecodeRequest_IsValid(t *testing.T) {
	config.Values.BaseURL = "http://localhost:3000/"
	config.Values.SlugLength = 7
	r := &DecodeRequest{URL: config.Values.BaseURL + "abcdef1"}
	if !r.IsValid() {
		t.Fatalf("expected valid slug")
	}
	bad := &DecodeRequest{URL: config.Values.BaseURL + "too-long-slug"}
	if bad.IsValid() {
		t.Fatalf("expected invalid slug length")
	}
}

func TestDecodeRequest_GetID(t *testing.T) {
	config.Values.BaseURL = "http://localhost:3000/"
	r := &DecodeRequest{URL: config.Values.BaseURL + "abc9999"}
	if r.GetID() != "abc9999" {
		t.Fatalf("unexpected id %s", r.GetID())
	}
}
