package logic

import (
	"context"

	"github.com/hieunguyendinhquoc98/go-shorten-url/config"
	"github.com/hieunguyendinhquoc98/go-shorten-url/internal/controller/http/v1/models"
	"github.com/hieunguyendinhquoc98/go-shorten-url/internal/entity"
)

func (l *logicImpl) Encode(ctx context.Context, req *models.EncodeRequest) (*models.EncodeResponse, error) {
	link, err := l.db.GetByIDOrURL(ctx, req.GetURL())
	if err != nil {
		return nil, err
	}
	if link != nil {
		return &models.EncodeResponse{ID: link.GetID(), ShortURL: link.GetShortURL(), URL: link.GetURL()}, nil
	}

	newLink, err := l.newLinkEntity(ctx, req.GetURL())
	if err != nil {
		return nil, err
	}

	if err = l.db.Create(ctx, newLink); err != nil {
		return nil, err
	}
	defer l.cache.Set(ctx, "sl:id:"+newLink.GetID(), newLink.URL, ttl)
	return &models.EncodeResponse{ID: newLink.GetID(), ShortURL: newLink.GetShortURL(), URL: newLink.GetURL()}, nil
}

func (l *logicImpl) newLinkEntity(ctx context.Context, url string) (*entity.Link, error) {
	seq, err := l.db.GetSequence(ctx)
	if err != nil {
		return nil, err
	}
	id := makeSlugFixedLen(seq, config.Values.SecretKey, config.Values.SlugLength)
	return &entity.Link{
		ID:  id,
		URL: url,
	}, nil
}

const alphabet = "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"

func base62Fixed(n uint64, l int) string {
	b := make([]byte, l)
	for i := l - 1; i >= 0; i-- {
		b[i] = alphabet[n%62]
		n /= 62
	}
	return string(b)
}

// obfuscate64 applies a fast keyed 64-bit permutation to a sequence value.
// It XORs with the secret key, multiplies by an odd 64-bit constant (bijective mod 2^64),
// then rotates left to diffuse bits.
// Result: reversible 1‑1 mapping used to hide
// sequential IDs before Base62 encoding. Not cryptographic.
func obfuscate64(x, key uint64) uint64 {
	const C = 0x9E3779B97F4A7C15 // odd constant ensures multiplication mod 2^64 is bijective
	const r = 17                 // rotation distance chosen to mix bits from different lanes
	y := (x ^ key) * C
	return (y << r) | (y >> (64 - r)) // left rotate by r bits
}

func pow62(l int) uint64 {
	var p uint64 = 1
	for i := 0; i < l; i++ {
		p *= 62
	}
	return p
}

func makeSlugFixedLen(seq, key uint64, l int) string {
	M := pow62(l)
	y := obfuscate64(seq, key)
	for y >= M {
		y = obfuscate64(y, key)
	}
	return base62Fixed(y, l)
}
