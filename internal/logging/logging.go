package logging

/*
Author github.com/7om3k
*/

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
)

const LoggerAccessKey string = "app-logger"

var LoggerFromContextError = errors.New("error getting logger from context")

func AttachLoggerToContext(ctx context.Context, logger *slog.Logger) context.Context {
	return context.WithValue(ctx, LoggerAccessKey, logger)
}

func GetLoggerFromContext(ctx context.Context) (*slog.Logger, error) {
	v := ctx.Value(LoggerAccessKey)
	if v == nil {
		return nil, fmt.Errorf("%w: no logger found in context", LoggerFromContextError)
	}

	l, ok := v.(*slog.Logger)
	if !ok {
		return nil, fmt.Errorf("%w: invalid logger found in context", LoggerFromContextError)
	}

	return l, nil
}

// GetLoggerFromRequest gets logger from http request.
func GetLoggerFromRequest(r *http.Request) (*slog.Logger, error) {
	l, err := GetLoggerFromContext(r.Context())

	if err != nil {
		return nil, fmt.Errorf("error getting logger from request context: %v", err)
	}

	return l, nil
}
