package logic

import (
	"context"
	"testing"

	"github.com/pkg/errors"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/hieunguyendinhquoc98/go-shorten-url/config"
	"github.com/hieunguyendinhquoc98/go-shorten-url/internal/controller/http/v1/models"
	"github.com/hieunguyendinhquoc98/go-shorten-url/internal/entity"
	repoMocks "github.com/hieunguyendinhquoc98/go-shorten-url/internal/repo/mocks"
)

func Test_Encode_Return_Existing(t *testing.T) {
	config.Values.SecretKey = 12345
	config.Values.SlugLength = 7
	config.Values.BaseURL = "http://localhost:3000/"

	repo := repoMocks.NewLinkRepo(t)
	cache := newStubCache()
	// existing link
	link := &entity.Link{ID: "abc1234", URL: "https://example.com"}
	repo.EXPECT().GetByIDOrURL(context.Background(), link.URL).Return(link, nil)

	l := &logicImpl{db: repo, cache: cache}
	resp, err := l.Encode(context.Background(), &models.EncodeRequest{URL: link.URL})
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	assert.Equal(t, link.ID, resp.ID)
	assert.Equal(t, link.URL, resp.URL)
	assert.Equal(t, link.GetShortURL(), resp.ShortURL)
}

func Test_Encode_New_Link(t *testing.T) {
	config.Values.SecretKey = 777
	config.Values.SlugLength = 6
	config.Values.BaseURL = "http://localhost:3000/"

	repo := repoMocks.NewLinkRepo(t)
	cache := newStubCache()
	url := "https://golang.org"

	repo.EXPECT().GetByIDOrURL(context.Background(), url).Return(nil, nil)
	repo.EXPECT().GetSequence(context.Background()).Return(uint64(10), nil)
	// capture created entity
	repo.EXPECT().Create(context.Background(), mock.MatchedBy(func(l *entity.Link) bool {
		return len(l.ID) == config.Values.SlugLength && l.URL == url
	})).Return(nil)

	l := &logicImpl{db: repo, cache: cache}
	resp, err := l.Encode(context.Background(), &models.EncodeRequest{URL: url})
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	assert.Equal(t, url, resp.URL)
	assert.Len(t, resp.ID, config.Values.SlugLength)
	assert.Equal(t, resp.ShortURL, config.Values.BaseURL+resp.ID)
}

func Test_Encode_Error_From_RepoSequence(t *testing.T) {
	config.Values.SecretKey = 1
	config.Values.SlugLength = 7
	repo := repoMocks.NewLinkRepo(t)
	cache := newStubCache()
	url := "https://example.com/error"
	repo.EXPECT().GetByIDOrURL(context.Background(), url).Return(nil, nil)
	repo.EXPECT().GetSequence(context.Background()).Return(uint64(0), errors.New("seq fail"))
	l := &logicImpl{db: repo, cache: cache}
	_, err := l.Encode(context.Background(), &models.EncodeRequest{URL: url})
	if err == nil {
		t.Fatalf("expected error")
	}
}
