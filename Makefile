ODIR := build/_output
DOCKERFILES = $(shell cd build && find */ -name 'Dockerfile' -print)

export REGISTRY ?= alfarady
export SERVICE ?= boilerplate
export VAR_SERVICES ?= $(foreach path, $(DOCKERFILES), $(path:%/Dockerfile=%))

.PHONY: all compile build push proto

all: compile build push

compile: $(ODIR)
	@$(foreach svc, $(VAR_SERVICES), \
		echo "Compiling service: $(svc)"; \
		GOOS=linux GOARCH=arm64 go build -o $(ODIR)/$(svc) cmd/$(svc)/main.go;)

build:
	@$(foreach svc, $(VAR_SERVICES), \
		echo "Building Docker image for service: $(svc)"; \
		docker build -t $(REGISTRY)/${SERVICE}-$(svc):latest -f build/$(svc)/Dockerfile .;)

push:
	@$(foreach svc, $(VAR_SERVICES), \
		echo "Pushing Docker image for service: $(svc)"; \
		docker push $(REGISTRY)/${SERVICE}-$(svc):latest;)

proto:
	protoc --go_out=. --go-grpc_out=require_unimplemented_servers=false:. ./proto/product.proto
test:
	go test ./... -coverprofile coverage.out
app-product-fuzz-test:
	go test ./internal/adapters/app/product -fuzz=app/product
core-product-fuzz-test:
	go test ./internal/adapters/core/product -fuzz=core/product