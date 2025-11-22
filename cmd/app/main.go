package main

import (
	"context"
	"crypto/rand"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"github.com/hieunguyendinhquoc98/go-shorten-url/config"
	v1 "github.com/hieunguyendinhquoc98/go-shorten-url/internal/controller/http/v1"
	"github.com/hieunguyendinhquoc98/go-shorten-url/internal/logic"
	"github.com/hieunguyendinhquoc98/go-shorten-url/pkg/logx"
)

func main() {
	var seed [8]byte
	_, err := rand.Read(seed[:])
	if err != nil {
		logx.Panicf("failed to initialize secure random seed: %v", err)
	}
	config.LoadConfigs()
	// Bootstrap to load environment configuration.
	logx.New(logx.WithLevel(config.Values.LoggerLevel))

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	conn, err := initDatabaseConn(ctx)
	if err != nil {
		logx.Panicf("init database failed: %v", err)
	}

	cache, err := initCache(ctx)
	if err != nil {
		logx.Panicf("init redis failed: %v", err)
	}

	defer func() {
		conn.Release()
		_ = cache.Close()
	}()

	logicInstance := logic.New(&logic.Deps{
		DBConn: conn,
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

func initDatabaseConn(ctx context.Context) (*pgxpool.Conn, error) {
	cfg, err := pgxpool.ParseConfig(config.Values.DatabaseURL)
	if err != nil {
		return nil, err
	}
	cfg.ConnConfig.Tracer = logx.NewQueryTracer()
	pool, err := pgxpool.NewWithConfig(context.Background(), cfg)
	if err != nil {
		return nil, err
	}

	conn, err := pool.Acquire(ctx)
	if err != nil {
		return nil, err
	}

	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err = conn.Ping(pingCtx); err != nil {
		return nil, err
	}
	logx.Infoln("connected to database successfully")
	return conn, nil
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
