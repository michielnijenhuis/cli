# source: https://github.com/spf13/cobra/blob/main/Makefile

BIN="./bin"
SRC=$(shell find . -name "*.go")

ifeq (, $(shell which golangci-lint))
$(warning "could not find golangci-lint in $(PATH), run: curl -sfL https://install.goreleaser.com/github.com/golangci/golangci-lint.sh | sh")
endif

.PHONY: fmt lint test install_deps clean

default: all

all: fmt test

fmt:
	$(info ******************** checking formatting ********************)
	@test -z $(shell gofmt -l $(SRC)) || (gofmt -d $(SRC); exit 1)

lint:
	$(info ******************** running lint tools ********************)
	golangci-lint run -v

test: install_deps
	$(info ******************** running tests ********************)
	go test -v ./...

install_deps:
	$(info ******************** downloading dependencies ********************)
	go get -v ./...

install:
	$(info ******************** installing CLI command ********************)
	go install ./cmd/cli

compile:
	$(info ******************** compiling CLI command ********************)
	# Build for Linux (amd64 & arm64), macOS (arm64 & amd64), and Windows (amd64)
	GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o dist/mycli-linux-amd64 .
	GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -o dist/mycli-linux-arm64 .
	GOOS=darwin GOARCH=arm64 CGO_ENABLED=0 go build -o dist/mycli-darwin-arm64 .
	GOOS=darwin GOARCH=amd64 CGO_ENABLED=0 go build -o dist/mycli-darwin-amd64 .
	GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -o dist/mycli-windows-amd64.exe .

release:
	@if [ -z "$(TAG)" ]; then \
		echo "Error: TAG is required. Usage: make release TAG=v0.1.0"; \
		exit 1; \
	fi
	@case "$(TAG)" in \
		v*) ;; \
		*) echo "Error: TAG must start with 'v' (e.g. v0.1.0)"; exit 1 ;; \
	esac
	@if [ -n "$$(git status --porcelain)" ]; then \
		echo "Error: working tree has uncommitted changes"; \
		exit 1; \
	fi
	git tag -a "$(TAG)" -m "Release $(TAG)"
	git push origin "$(TAG)"
	
clean:
	rm -rf $(BIN)