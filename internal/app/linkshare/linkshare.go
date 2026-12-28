package linkshare

import (
	"fmt"
	"net/http"
	"os"

	"github.com/7om3k/goprojects/internal/logging"
	"github.com/7om3k/goprojects/internal/postgres"
	"github.com/jackc/pgx/v5/pgxpool"
)

func ConnectPostgres() *pgxpool.Pool {
	dbPassword := os.Getenv("DB_PASSWORD")

	if dbPassword == "" {
		fmt.Fprintln(os.Stderr, "error: database password not set")
		os.Exit(1)
	}

	dbName := os.Getenv("DB_NAME")
	dbPort := os.Getenv("DB_PORT")
	dbUser := os.Getenv("DB_USER")

	switch {
	case dbName == "":
		dbName = "postgres"
		fmt.Fprintln(os.Stdout, "database name not set, used default database name")
		fallthrough
	case dbPort == "":
		dbPort = "5432"
		fmt.Fprintln(os.Stdout, "database port not set, used default port")
		fallthrough
	case dbUser == "":
		dbUser = "postgres"
		fmt.Fprintln(os.Stdout, "database user not set, used default postgres user")
	}

	// A pool returns without waiting for any connections to be established
	poolErr, pool := postgres.Connect(dbName, dbPort, dbUser, dbPassword)

	if poolErr != nil {
		fmt.Fprintf(os.Stderr, "Error connecting postgres: %v\n", poolErr)
	}

	return pool
}

// AppHandler implements http.Handler interface
type AppHandler func(http.ResponseWriter, *http.Request) error

func (f AppHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	l, err := logging.GetLoggerFromRequest(r)
	if err != nil {
		panic(err.Error())
	}

	if err := f(w, r); err != nil {
		// TODO: Consider to add stack trace for log
		l.Error(err.Error())
		http.Error(w, "", http.StatusInternalServerError)
	}
}

func GetStringPointerEmptyAsNil(v string) *string {
	if v == "" {
		return nil
	}
	return &v
}
