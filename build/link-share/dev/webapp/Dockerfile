FROM golang:1.27
LABEL author="github.com/7om3k"

WORKDIR /usr/src/app

# pre-copy/cache go.mod for pre-downloading dependencies and only redownloading them in subsequent builds if they change
COPY go.mod ./
RUN go get github.com/jackc/pgx/v5/pgxpool@v5.13.0

COPY "cmd/http/link-share" "./cmd/http/link-share"

COPY internal/app/linkshare ./internal/app/linkshare
COPY internal/postgres ./internal/postgres
COPY internal/logging ./internal/logging

COPY httpserver ./httpserver

RUN go build -v -o /usr/local/bin/app ./cmd/http/link-share/main.go

CMD ["app"]
