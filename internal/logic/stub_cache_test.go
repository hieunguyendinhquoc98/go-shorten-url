package logic

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

// stubCache is a minimal redis client stub used in unit tests.
type stubCache struct {
	store map[string]string
}

func newStubCache() *stubCache { return &stubCache{store: make(map[string]string)} }

func (s *stubCache) Get(ctx context.Context, key string) *redis.StringCmd {
	v, ok := s.store[key]
	if !ok {
		return redis.NewStringResult("", redis.Nil)
	}
	return redis.NewStringResult(v, nil)
}

func (s *stubCache) Set(ctx context.Context, key string, value interface{}, expiration time.Duration) *redis.StatusCmd {
	if str, ok := value.(string); ok {
		s.store[key] = str
	} else {
		s.store[key] = ""
	}
	return redis.NewStatusResult("OK", nil)
}
