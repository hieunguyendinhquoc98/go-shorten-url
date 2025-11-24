package middleware

import (
	"github.com/gin-gonic/gin"
	"github.com/hieunguyendinhquoc98/go-shorten-url/config"
	"github.com/hieunguyendinhquoc98/go-shorten-url/pkg/logx"
	"github.com/redis/go-redis/v9"
	"github.com/ulule/limiter/v3"
	mgin "github.com/ulule/limiter/v3/drivers/middleware/gin"
	limterStore "github.com/ulule/limiter/v3/drivers/store/redis"
)

const prefixLimiter = "limiter"

func NewLimiter(cli *redis.Client) gin.HandlerFunc {
	if cli == nil || len(config.Values.RateFormat) == 0 {
		return func(c *gin.Context) { c.Next() }
	}

	serverRate, err := limiter.NewRateFromFormatted(config.Values.RateFormat)
	if err != nil {
		logx.Panicf("limiter: create rate limit failed on err: %v", err)
		return nil
	}

	// Create a store with the redis client.
	store, e3 := limterStore.NewStoreWithOptions(cli, limiter.StoreOptions{
		Prefix: prefixLimiter,
	})

	if e3 != nil {
		logx.Panicf("limiter: create redis rate limit store failed on err: %v", e3)
		return nil
	}

	return mgin.NewMiddleware(limiter.New(store, serverRate))
}
