SHELL:=/bin/bash
PROJECT_NAME=app
GO_FILES=$(shell go list ./... | grep -v /vendor/)
BUILD_TAG=$(shell cat VERSION)
DOCKER_IMAGE=$(PROJECT_NAME):$(BUILD_TAG)
GOFLAGS=-ldflags="-s -w"

.SILENT:

install:
	@go mod tidy

build: install
	@CGO_ENABLED=0 GOOS=linux go build -trimpath ${GOFLAGS} -o bin/$(PROJECT_NAME) cmd/main.go

clean:
	@rm -rf bin/
	@rm -rf tmp/

format:
	@go vet $(GO_FILES)
	@go fmt $(GO_FILES)

dev:
	@air

test:
	@go test $(GO_FILES) -cover

docker: build
	@docker build -t $(DOCKER_IMAGE) .
