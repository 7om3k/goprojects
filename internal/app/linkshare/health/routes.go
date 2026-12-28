package health

import (
	"github.com/7om3k/goprojects/httpserver"
	"github.com/7om3k/goprojects/internal/app/linkshare"
)

func RegisterHealthRoutes(server *httpserver.HttpServer) {
	server.RegisterPublicHandler("/api/health",
		linkshare.AppHandler(healthCheckHandler))
}
