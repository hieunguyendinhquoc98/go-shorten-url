package logic

import (
	"context"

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

type logicImpl struct {
	db    repo.LinkRepo
	cache *redis.Client
}

type Deps struct {
	DBConn *pgxpool.Conn
	Cache  *redis.Client
}

func New(deps *Deps) Logic {
	return &logicImpl{
		db:    repo.NewLinkRepo(deps.DBConn),
		cache: deps.Cache,
	}
}
