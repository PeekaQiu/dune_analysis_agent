package main

import (
	"AIWorkHelper/internal/handler/ws"
	"flag"
	"sync"

	"AIWorkHelper/internal/config"
	"AIWorkHelper/internal/handler/api"
	"AIWorkHelper/internal/svc"
	"AIWorkHelper/pkg/conf"
)

type Serve interface {
	Run() error
}

const (
	Api = "api"

	// add other module
)

var (
	configFile = flag.String("f", "./etc/api.yaml", "the config file")
	modeType   = flag.String("m", "api", "server run mod")

	sw sync.WaitGroup
)

func main() {
	flag.Parse()

	var cfg config.Config
	conf.MustLoad(*configFile, &cfg)

	sw.Add(1)
	// 运行http服务
	go func() {
		defer sw.Done()
		svc, err := svc.NewServiceContext(cfg)
		if err != nil {
			panic(err)
		}
		srv := api.NewHandle(svc)
		srv.Run()
	}()
	sw.Add(1)
	// 运行websocket服务
	go func() {
		defer sw.Done()
		svc, err := svc.NewServiceContext(cfg)
		if err != nil {
			panic(err)
		}
		srv := ws.NewWs(svc)
		srv.Run()
	}()

	sw.Wait()
}
