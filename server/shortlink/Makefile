.PHONY: proto build run test docker

proto:
	kratosx proto client api/shortlink/errors/proto/errors.proto
	kratosx proto client api/shortlink/proto/shortlink.proto
	kratosx proto client api/shortlink/proto/shortlink_service.proto

build:
	go build -ldflags="-s -w" -o shortlink main.go

run:
	go run main.go -conf conf/

test:
	go test ./... -count=1

docker:
	docker build -t shortlink:latest .
