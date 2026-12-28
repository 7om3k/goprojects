package postgres

/*
Author github.com/7om3k
*/

import (
	"context"
	"fmt"
	"net/http"
	"net/url"

	"github.com/jackc/pgx/v5/pgxpool"
)

const ConnectionPoolAccessKey string = "postgresql-connection-pool"

func Connect(dbName, dbPort, dbUser, dbPassword string) (error, *pgxpool.Pool) {
	databaseUrl := url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(dbUser, dbPassword),
		Host:   fmt.Sprintf("%s:%s", dbName, dbPort),
		Path:   "postgres",
	}

	pool, err := pgxpool.New(context.Background(), databaseUrl.String())
	if err != nil {
		return fmt.Errorf("unable to connect to database: %x\n", err), nil
	}

	return nil, pool
}

// GetConnectionPoolFromRequest gets concurrency-safe connection pool for pgx from http request.
func GetConnectionPoolFromRequest(r *http.Request) (*pgxpool.Pool, error) {
	p, pErr := getConnectionPoolFromContext(r.Context())

	if pErr != nil {
		return nil, fmt.Errorf("error getting connection pool from request context: %v\n", pErr)
	}

	return p, nil
}

func GetPostgresConnectionHttpMiddleware(db *pgxpool.Pool) func(handler http.Handler) http.Handler {
	return func(handler http.Handler) http.Handler {
		h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := attachConnectionPoolToContext(r.Context(), db)
			handler.ServeHTTP(w, r.WithContext(ctx))
		})

		return h
	}
}

func attachConnectionPoolToContext(ctx context.Context, db *pgxpool.Pool) context.Context {
	return context.WithValue(ctx, ConnectionPoolAccessKey, db)
}

func getConnectionPoolFromContext(ctx context.Context) (*pgxpool.Pool, error) {
	value := ctx.Value(ConnectionPoolAccessKey)

	if value == nil {
		return nil, fmt.Errorf("no connection pool found in context")
	}

	pool, ok := value.(*pgxpool.Pool)

	if !ok {
		return nil, fmt.Errorf("invalid connection pool found in context")
	}

	return pool, nil
}
