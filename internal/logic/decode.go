package logic

import (
	"context"
	"github.com/hieunguyendinhquoc98/go-shorten-url/pkg/logx"
	"time"

	"github.com/hieunguyendinhquoc98/go-shorten-url/internal/controller/http/v1/models"
)

const ttl = time.Minute * 5

func (l *logicImpl) Decode(ctx context.Context, req *models.DecodeRequest) (*models.DecodeResponse, error) {
	if v, err := l.cache.Get(ctx, "sl:id:"+req.GetID()).Result(); err == nil {
		logx.Debugf("logic: cache hit for id %s", req.GetID())
		return &models.DecodeResponse{OriginalURL: v},
			nil
	}
	link, err := l.db.GetByIDOrURL(ctx, req.GetID())
	if link == nil {
		return &models.DecodeResponse{}, nil
	}
	if err != nil {
		return nil, err
	}
	defer l.cache.Set(ctx, "sl:id:"+req.GetID(), link.URL, ttl)
	return &models.DecodeResponse{OriginalURL: link.URL}, nil
}
