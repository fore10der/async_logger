.PHONY: install gen test

install:
	go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.27.1
	go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.2.0

gen: check-env
	protoc --version # 3.19.3
	protoc-gen-go --version # v1.27.1
	protoc-gen-go-grpc --version # 1.2.0
	protoc --go_out=. --go_opt=paths=source_relative --go-grpc_out=. --go-grpc_opt=paths=source_relative service.proto
	# go_package in service.proto already sets package main, no post-processing needed

test:
	go test -v -race

check-env:
ifndef GOBIN
	$(error GOBIN is undefined, set GOBIN so protoc can see installed plugins in PATH)
endif
