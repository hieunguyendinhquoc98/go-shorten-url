package repo

import (
	"context"
	"database/sql"
	"errors"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/hieunguyendinhquoc98/go-shorten-url/internal/entity"
)

type LinkRepo interface {
	GetByIDOrURL(context.Context, string) (*entity.Link, error)
	Create(context.Context, *entity.Link) error
	GetSequence(context.Context) (uint64, error)
}

var _ LinkRepo = (*linkRepoImpl)(nil)

func NewLinkRepo(conn *pgxpool.Conn) LinkRepo {
	return &linkRepoImpl{
		conn: conn,
	}
}

type linkRepoImpl struct {
	conn *pgxpool.Conn
}

func (l *linkRepoImpl) GetByIDOrURL(ctx context.Context, id string) (*entity.Link, error) {
	var link entity.Link
	if err := l.conn.QueryRow(ctx, `SELECT id,url,created_at FROM links WHERE id=$1 OR url=$2`, id, id).Scan(&link.ID, &link.URL, &link.CreatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &link, nil
}

func (l *linkRepoImpl) Create(ctx context.Context, link *entity.Link) error {
	_, err := l.conn.Exec(ctx, `INSERT INTO links(id, url) VALUES ($1,$2) ON CONFLICT (url) DO NOTHING`, link.GetID(), link.GetURL())
	if err != nil {
		return err
	}
	return nil
}

func (l *linkRepoImpl) GetSequence(ctx context.Context) (uint64, error) {
	var seq uint64
	if err := l.conn.QueryRow(ctx, `SELECT nextval('link_seq')`).Scan(&seq); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, nil
		}
		return 0, err
	}
	return seq, nil
}
