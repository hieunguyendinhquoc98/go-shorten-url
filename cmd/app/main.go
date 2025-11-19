package main

import (
	"math/rand"
	"time"

	v1 "github.com/hieunguyendinhquoc98/go-shorten-url/internal/controller/http/v1"

	"github.com/hieunguyendinhquoc98/go-shorten-url/config"
	"github.com/hieunguyendinhquoc98/go-shorten-url/pkg/logx"
)

func main() {
	rand.New(rand.NewSource(time.Now().UnixNano()))
	config.LoadConfigs()
	// bootstrapping
	logx.New(logx.WithLevel(config.Values.LoggerLevel))

	server := v1.NewServer(&v1.Dependencies{})
	if e := server.Gin.Run(config.Values.ServerAddress); e != nil {
		logx.Panicf("main : failed to start server on err %v", e)
	}
}
