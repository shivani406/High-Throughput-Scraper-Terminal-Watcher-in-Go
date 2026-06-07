.DEFAULT_GOAL := build  # the default build path when nothing is specified

fmt:
		go fmt./...
.PHONY:fmt
lint: fmt
		golint ./...
.PHONY:lint

vet: fmt
		go vet ./...
.PHONY:vet
build: vet
		go build sample.go
.PHONY:build
