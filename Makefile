.PHONY: fmt run build clean

APP_NAME    := label_tool
BUILD_DIR   := build
MAIN_PATH   := .

# --- 代码规范检查 ---
fmt:
	@echo "==> go fmt ./..."
	go fmt ./...
	@echo "==> go vet ./..."
	go vet ./...
	@echo "==> fmt & vet passed"

# --- 本地开发联调（编译 + 启动）---
run:
	@echo "==> building & starting server on :8080"
	go run $(MAIN_PATH)

# --- 一键跨平台编译 ---
build: build-windows build-linux build-darwin
	@echo "==> cross-platform build complete: $(BUILD_DIR)/"

build-windows:
	@echo "==> building windows/amd64"
	GOOS=windows GOARCH=amd64 CGO_ENABLED=0 \
		go build -ldflags="-s -w" -o $(BUILD_DIR)/$(APP_NAME)_windows.exe $(MAIN_PATH)

build-linux:
	@echo "==> building linux/amd64"
	GOOS=linux GOARCH=amd64 CGO_ENABLED=0 \
		go build -ldflags="-s -w" -o $(BUILD_DIR)/$(APP_NAME)_linux $(MAIN_PATH)

build-darwin:
	@echo "==> building darwin/amd64 (Intel Mac)"
	GOOS=darwin GOARCH=amd64 CGO_ENABLED=0 \
		go build -ldflags="-s -w" -o $(BUILD_DIR)/$(APP_NAME)_darwin_amd64 $(MAIN_PATH)
	@echo "==> building darwin/arm64 (Apple Silicon)"
	GOOS=darwin GOARCH=arm64 CGO_ENABLED=0 \
		go build -ldflags="-s -w" -o $(BUILD_DIR)/$(APP_NAME)_darwin_arm64 $(MAIN_PATH)

# --- 清理编译产物 ---
clean:
	@echo "==> cleaning build artifacts"
	rm -rf $(BUILD_DIR)
	rm -f labels.json
