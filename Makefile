.PHONY: run build test lint export credits docker

BASE_URL ?=

run:
	go run ./cmd/kafana serve

build:
	CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o bin/kafana ./cmd/kafana

test:
	go test ./...

lint:
	go vet ./...
	@test -z "$$(gofmt -l .)" || (gofmt -l . && echo "run gofmt on the files above" && exit 1)

export:
	go run ./cmd/kafana export -out dist -base-url "$(BASE_URL)"

credits:
	go run ./cmd/kafana credits > CREDITS.md

docker:
	docker build -t http-kafana .
