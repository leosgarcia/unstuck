.PHONY: build test windows
build:
	mkdir -p dist
	go build -trimpath -ldflags="-s -w" -o dist/ ./cmd/...
test:
	go test -trimpath ./...
	go vet ./...
windows:
	bash scripts/windows.sh
	bash scripts/package.sh windows amd64
