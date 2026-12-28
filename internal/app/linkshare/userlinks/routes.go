package userlinks

import (
	"github.com/7om3k/goprojects/httpserver"
	"github.com/7om3k/goprojects/internal/app/linkshare"
)

func RegisterUserLinksRoutes(server *httpserver.HttpServer, args ...httpserver.Middleware) {
	server.RegisterPublicHandler("GET /api/user-links",
		linkshare.AppHandler(listUserLinksHandler), args...)
	server.RegisterPublicHandler("GET /api/user-links/{id}",
		linkshare.AppHandler(getUserLinkHandler), args...)
	server.RegisterPublicHandler("POST /api/user-links",
		linkshare.AppHandler(addUserLinkHandler), args...)
	server.RegisterPublicHandler("PUT /api/user-links/{id}",
		linkshare.AppHandler(updateUserLinkHandler), args...)
	server.RegisterPublicHandler("DELETE /api/user-links/{id}",
		linkshare.AppHandler(deleteUserLinkHandler), args...)
}
