package repo

import (
	"context"
	"database/sql"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/hieunguyendinhquoc98/go-shorten-url/internal/entity"
)

type LinkRepo interface {
	GetByIDOrURL(context.Context, string) (*entity.Link, error)
	Create(context.Context, *entity.Link) error
	GetSequence(context.Context) (uint64, error)
}

var _ LinkRepo = (*linkRepoImpl)(nil)

// PgxPool is an interface that abstracts pgxpool.Pool methods used in the repository.
type PgxPool interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}

func NewLinkRepo(pool *pgxpool.Pool) LinkRepo { return &linkRepoImpl{pool: pool} }

type linkRepoImpl struct {
	pool PgxPool
}

func (l *linkRepoImpl) GetByIDOrURL(ctx context.Context, id string) (*entity.Link, error) {
	var link entity.Link
	if err := l.pool.QueryRow(ctx, `SELECT id,url,created_at FROM links WHERE id=$1 OR url=$2`, id, id).Scan(&link.ID, &link.URL, &link.CreatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) || errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &link, nil
}

func (l *linkRepoImpl) Create(ctx context.Context, link *entity.Link) error {
	_, err := l.pool.Exec(ctx, `INSERT INTO links(id, url) VALUES ($1,$2) ON CONFLICT (url) DO NOTHING`, link.GetID(), link.GetURL())
	return err
}

func (l *linkRepoImpl) GetSequence(ctx context.Context) (uint64, error) {
	var seq uint64
	if err := l.pool.QueryRow(ctx, `SELECT nextval('link_seq')`).Scan(&seq); err != nil {
		if errors.Is(err, sql.ErrNoRows) || errors.Is(err, pgx.ErrNoRows) {
			return 0, nil
		}
		return 0, err
	}
	return seq, nil
}
