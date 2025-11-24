package logic

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/hieunguyendinhquoc98/go-shorten-url/config"
	"github.com/hieunguyendinhquoc98/go-shorten-url/internal/controller/http/v1/models"
	"github.com/hieunguyendinhquoc98/go-shorten-url/internal/entity"
	repoMocks "github.com/hieunguyendinhquoc98/go-shorten-url/internal/repo/mocks"
)

func TestDecode_CacheHit(t *testing.T) {
	cache := newStubCache()
	cache.Set(context.Background(), "sl:id:abc123", "https://cache.com", ttl)
	repo := repoMocks.NewLinkRepo(t)
	l := &logicImpl{db: repo, cache: cache}
	config.Values.BaseURL = "http://localhost:3000/"
	resp, err := l.Decode(context.Background(), &models.DecodeRequest{URL: config.Values.BaseURL + "abc123"})
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	assert.Equal(t, "https://cache.com", resp.OriginalURL)
}

func TestDecode_DBLookup(t *testing.T) {
	config.Values.BaseURL = "http://localhost:3000/"
	repo := repoMocks.NewLinkRepo(t)
	cache := newStubCache()
	link := &entity.Link{ID: "abc999", URL: "https://fromdb.com"}
	repo.EXPECT().GetByIDOrURL(context.Background(), link.ID).Return(link, nil)
	l := &logicImpl{db: repo, cache: cache}
	resp, err := l.Decode(context.Background(), &models.DecodeRequest{URL: link.ID})
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	assert.Equal(t, link.URL, resp.OriginalURL)
	cached := cache.Get(context.Background(), "sl:id:"+link.ID)
	assert.Equal(t, link.URL, cached.Val())
}

func TestDecode_DBNotFound(t *testing.T) {
	config.Values.BaseURL = "http://localhost:3000/"
	repo := repoMocks.NewLinkRepo(t)
	cache := newStubCache()
	repo.EXPECT().GetByIDOrURL(context.Background(), "missing123").Return(nil, nil)
	l := &logicImpl{db: repo, cache: cache}
	resp, err := l.Decode(context.Background(), &models.DecodeRequest{URL: "missing123"})
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	assert.Equal(t, "", resp.OriginalURL)
}

func TestDecode_DBError(t *testing.T) {
	config.Values.BaseURL = "http://localhost:3000/"
	repo := repoMocks.NewLinkRepo(t)
	cache := newStubCache()
	repo.EXPECT().GetByIDOrURL(context.Background(), "err123").Return(nil, errors.New("db fail"))
	l := &logicImpl{db: repo, cache: cache}
	_, err := l.Decode(context.Background(), &models.DecodeRequest{URL: "err123"})
	if err == nil {
		t.Fatalf("expected error")
	}
}
