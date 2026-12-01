.PHONY: run worker migrate build test test-integration tidy fmt vet loadtest docker

DATABASE_URL ?= postgres://elira:elirallocalhost:5432/elira?sslmode=disable
TEST_DATABASE_URL ?= postgres://elira:elirallocalhost:5432/elira_test?sslmode=disable

run:
	DATABASE_URL=$(DATABASE_URL) go run ./cmd/server

worker:
	DATABASE_URL=$(DATABASE_URL) go run ./cmd/worker

migrate:
	DATABASE_URL=$(DATABASE_URL) go run ./cmd/migrate up

build:
	go build -o bin/server ./cmd/server
	go build -o bin/worker ./cmd/worker
	go build -o bin/migrate ./cmd/migrate

test:
	go test ./...

test-integration:
	TEST_DATABASE_URL=$(TEST_DATABASE_URL) go test -count=1 ./...

tidy:
	go mod tidy

fmt:
	gofmt -w .

vet:
	go vet ./...

loadtest:
	k6 run ../scripts/load_test.js

docker:
	docker build -t elira/api .
