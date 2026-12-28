package main

/*
Author github.com/7om3k
*/

import (
	"github.com/7om3k/goprojects/httpserver"
	"github.com/7om3k/goprojects/internal/app/linkshare"
	"github.com/7om3k/goprojects/internal/app/linkshare/health"
	"github.com/7om3k/goprojects/internal/app/linkshare/userlinks"
	"github.com/7om3k/goprojects/internal/postgres"
)

func main() {
	serv := httpserver.NewHttpServerWithConfig(httpserver.ServerConfig{Port: 8080})

	conn := linkshare.ConnectPostgres()
	pm := postgres.GetPostgresConnectionHttpMiddleware(conn)

	userlinks.RegisterUserLinksRoutes(serv, pm)
	health.RegisterHealthRoutes(serv)

	serv.Start()
}
