package main

import (
	"context"
	"crypto/rand"
	"fmt"
	"time"

	"golang.org/x/sync/errgroup"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"github.com/hieunguyendinhquoc98/go-shorten-url/config"
	v1 "github.com/hieunguyendinhquoc98/go-shorten-url/internal/controller/http/v1"
	"github.com/hieunguyendinhquoc98/go-shorten-url/internal/logic"
	"github.com/hieunguyendinhquoc98/go-shorten-url/pkg/logx"
)

func main() {
	var seed [8]byte
	if _, err := rand.Read(seed[:]); err != nil {
		logx.Panicf("failed to initialize secure random seed: %v", err)
	}
	config.LoadConfigs()
	// Bootstrap to load environment configuration.
	logx.New(logx.WithLevel(config.Values.LoggerLevel))

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var (
		err   error
		eg    errgroup.Group
		pool  *pgxpool.Pool
		cache *redis.Client
	)

	defer func() {
		pool.Close()
		_ = cache.Close()
	}()

	eg.Go(func() error {
		pool, err = initDatabasePool(ctx)
		return err
	})

	eg.Go(func() error {
		cache, err = initCache(ctx)
		return err
	})

	if err = eg.Wait(); err != nil {
		logx.Panicf("failed to initialize dependencies: %v", err)
	}

	logicInstance := logic.New(&logic.Deps{
		DBPool: pool,
		Cache:  cache,
	})

	server := v1.NewServer(&v1.Dependencies{
		Logic: logicInstance,
		Cache: cache,
	})

	if err = server.Run(config.Values.ServerAddress); err != nil {
		logx.Panicf("main : failed to start server on err %v", err)
	}
}

func initDatabasePool(ctx context.Context) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(config.Values.DatabaseURL)
	if err != nil {
		return nil, err
	}
	cfg.ConnConfig.Tracer = logx.NewQueryTracer()
	pool, err := pgxpool.NewWithConfig(context.Background(), cfg)
	if err != nil {
		return nil, err
	}
	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err = pool.Ping(pingCtx); err != nil {
		return nil, err
	}
	logx.Infoln("connected to database successfully")
	return pool, nil
}

func initCache(ctx context.Context) (*redis.Client, error) {
	opt, _ := redis.ParseURL(newRedisURL())
	rdb := redis.NewClient(opt)
	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if _, err := rdb.Ping(pingCtx).Result(); err != nil {
		return nil, err
	}
	logx.Infoln("connected to redis successfully")
	return rdb, nil
}

func newRedisURL() string {
	return fmt.Sprintf("redis://default:%s@%s:%d/0",
		config.Values.Redis.Password,
		config.Values.Redis.Host,
		config.Values.Redis.Port,
	)
}
