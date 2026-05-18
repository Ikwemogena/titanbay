APP_NAME ?= titanbay
DB_URL ?= postgres://postgres:postgres@localhost:5432/titanbay?sslmode=disable

.PHONY: test run build fmt tidy

test:
	DATABASE_URL="$(DB_URL)" go test ./...

run:
	DATABASE_URL="$(DB_URL)" go run .

build:
	go build -o bin/$(APP_NAME) .

fmt:
	gofmt -w .

tidy:
	go mod tidy
