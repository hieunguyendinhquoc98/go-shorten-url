package logic

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"github.com/hieunguyendinhquoc98/go-shorten-url/internal/controller/http/v1/models"
	"github.com/hieunguyendinhquoc98/go-shorten-url/internal/repo"
)

type Logic interface {
	Encode(context.Context, *models.EncodeRequest) (*models.EncodeResponse, error)
	Decode(context.Context, *models.DecodeRequest) (*models.DecodeResponse, error)
}

var _ Logic = (*logicImpl)(nil)

type CacheClient interface {
	Get(context.Context, string) *redis.StringCmd
	Set(context.Context, string, interface{}, time.Duration) *redis.StatusCmd
}

type logicImpl struct {
	db    repo.LinkRepo
	cache CacheClient
}

type Deps struct {
	DBPool *pgxpool.Pool
	Cache  *redis.Client
}

func New(deps *Deps) Logic {
	return &logicImpl{
		db:    repo.NewLinkRepo(deps.DBPool),
		cache: deps.Cache,
	}
}
