package repo

import (
	"context"

	"github.com/hieunguyendinhquoc98/go-shorten-url/internal/entity"
)

type LinkRepo interface {
	GetByID(context.Context, string) (*entity.Link, error)
	GetByURL(context.Context, string) (*entity.Link, error)
	Create(context.Context, *entity.Link) error
}

var _ LinkRepo = (*linkRepoImpl)(nil)

func NewLinkRepo() LinkRepo {
	return &linkRepoImpl{}
}

type linkRepoImpl struct {
}

func (l linkRepoImpl) GetByID(ctx context.Context, s string) (*entity.Link, error) {
	//TODO implement me
	panic("implement me")
}

func (l linkRepoImpl) GetByURL(ctx context.Context, s string) (*entity.Link, error) {
	//TODO implement me
	panic("implement me")
}

func (l linkRepoImpl) Create(ctx context.Context, link *entity.Link) error {
	//TODO implement me
	panic("implement me")
}
