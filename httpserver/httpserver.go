/*
Package httpserver
v0.0.1

Author github.com/7om3k

The package server provides light http server using entirely standard go packages with respect to their API.

At its core it utilizes good practices and ideas from https://go.dev/blog/error-handling-and-go article as well as from https://pkg.go.dev/golang.org/x/pkgsite/internal/middleware package.
*/
package httpserver

import (
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"slices"
	"uuid"

	"github.com/7om3k/goprojects/internal/logging"
)

type HttpServer struct {
	mux  *http.ServeMux
	addr string
	port int
}

type ServerConfig struct {
	Addr string
	Port int
}

func NewHttpServerWithConfig(config ServerConfig) *HttpServer {
	return &HttpServer{
		mux:  http.NewServeMux(),
		addr: config.Addr,
		port: config.Port,
	}
}

// RegisterPublicHandler registers http.handler function for the given pattern with server middlewares applied as well as those passed as arguments.
func (s *HttpServer) RegisterPublicHandler(pattern string, handler http.Handler, args ...Middleware) {
	m := []Middleware{serverBaseMiddleware}
	h := WrapMiddleware(handler, append(m, args...)...)
	s.mux.Handle(pattern, h)
}

func (s *HttpServer) Start() {
	log.Fatal(http.ListenAndServe(
		fmt.Sprintf("%s:%d", s.addr, s.port),
		s.mux,
	))
}

func serverBaseMiddleware(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var l *slog.Logger

		defer func() {
			if e := recover(); e != nil {
				if l != nil {
					l.Error(fmt.Sprintf("%v", e))
				}
				http.Error(w, "", http.StatusInternalServerError)
			}
		}()

		l = slog.New(slog.NewTextHandler(os.Stdout, nil)).With(
			slog.String("traceId", uuid.NewV4().String()),
			slog.String("method", r.Method),
			slog.String("host", r.Host), // TODO: compare it with r.RemoteAddr
			slog.String("path", r.URL.Path),
		)

		l.Info("received request")

		ctx := logging.AttachLoggerToContext(r.Context(), l)
		h.ServeHTTP(w, r.WithContext(ctx))
	})
}

type Middleware func(h http.Handler) http.Handler

// WrapMiddleware wraps http.Handler with middlewares of type Middleware
func WrapMiddleware(handler http.Handler, args ...Middleware) http.Handler {
	for _, mw := range slices.Backward(args) {
		handler = mw(handler)
	}

	return handler
}
