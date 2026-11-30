BINARY := loomy-gateway
OUT_DIR := build

.PHONY: web test build build-linux clean

web:
	cd web && npm ci && npm run build

test:
	go test -v -count=1 ./...

build: web
	mkdir -p $(OUT_DIR)
	CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o $(OUT_DIR)/$(BINARY) ./cmd/loomy-gateway

build-linux: web
	mkdir -p $(OUT_DIR)
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o $(OUT_DIR)/$(BINARY)-linux-amd64 ./cmd/loomy-gateway

clean:
	rm -rf $(OUT_DIR)
