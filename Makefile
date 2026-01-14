.PHONY: wasm build-wasm clean-wasm

# Build WASM module
wasm: build-wasm

build-wasm:
	@echo "Building Fluxor WASM EventBus Client..."
	@mkdir -p pkg/wasm/dist
	@GOOS=js GOARCH=wasm go build -o pkg/wasm/dist/fluxor.wasm ./pkg/wasm/main.go
	@cp $$(go env GOROOT)/misc/wasm/wasm_exec.js pkg/wasm/dist/
	@cp pkg/wasm/bindings.js pkg/wasm/dist/
	@echo "Build complete!"
	@echo "Output: pkg/wasm/dist/"

clean-wasm:
	@rm -rf pkg/wasm/dist
	@echo "Cleaned WASM build artifacts"

.PHONY: proto generate-proto clean-proto

# Generate Go code from protobuf definitions
proto: generate-proto

generate-proto:
	@echo "Generating Go code from protobuf definitions..."
	@if ! command -v protoc > /dev/null; then \
		echo "Error: protoc not found. Please install Protocol Buffers compiler:"; \
		echo "  macOS: brew install protobuf"; \
		echo "  Linux: apt-get install protobuf-compiler"; \
		echo "  Or download from: https://grpc.io/docs/protoc-installation/"; \
		exit 1; \
	fi
	@mkdir -p proto/fluxor/common proto/fluxor/queue
	@protoc \
		--go_out=. \
		--go_opt=paths=source_relative \
		proto/fluxor/common/*.proto
	@protoc \
		--go_out=. \
		--go_opt=paths=source_relative \
		--go-grpc_out=. \
		--go-grpc_opt=paths=source_relative \
		proto/fluxor/queue/*.proto
	@echo "Protobuf code generation complete!"

clean-proto:
	@echo "Cleaning generated protobuf code..."
	@find proto -name "*.pb.go" -delete
	@find proto -name "*_grpc.pb.go" -delete
	@echo "Cleaned protobuf build artifacts"

.PHONY: loadtest-build loadtest-server loadtest-server-bg loadtest-stop loadtest-smoke loadtest-quick loadtest-full loadtest-spike loadtest-stress loadtest-all loadtest-clean

# Loadtest configuration
LOADTEST_BASE_URL ?= http://localhost:8080
LOADTEST_BIN_DIR = loadtest/bin
LOADTEST_RESULTS_DIR = loadtest/results
LOADTEST_PID_FILE = $(LOADTEST_BIN_DIR)/test_server.pid

# Loadtest targets
loadtest-build:
	@echo "Building loadtest servers..."
	@mkdir -p $(LOADTEST_BIN_DIR)
	@go build -o $(LOADTEST_BIN_DIR)/test_server loadtest/test_server.go
	@go build -o $(LOADTEST_BIN_DIR)/simple_server loadtest/simple_server.go
	@echo "Loadtest servers built successfully!"
	@echo "Binaries: $(LOADTEST_BIN_DIR)/"

loadtest-server: loadtest-build
	@echo "Starting test server on :8080..."
	@echo "Press Ctrl+C to stop"
	@$(LOADTEST_BIN_DIR)/test_server

loadtest-server-bg: loadtest-build
	@if [ -f $(LOADTEST_PID_FILE) ] && kill -0 $$(cat $(LOADTEST_PID_FILE)) 2>/dev/null; then \
		echo "Test server is already running (PID: $$(cat $(LOADTEST_PID_FILE)))"; \
	else \
		echo "Starting test server in background..."; \
		$(LOADTEST_BIN_DIR)/test_server > $(LOADTEST_BIN_DIR)/test_server.log 2>&1 & \
		echo $$! > $(LOADTEST_PID_FILE); \
		echo "Test server started (PID: $$(cat $(LOADTEST_PID_FILE)))"; \
		echo "Waiting for server to be ready..."; \
		for i in 1 2 3 4 5; do \
			if curl -s $(LOADTEST_BASE_URL)/health > /dev/null 2>&1; then \
				echo "Server is ready!"; \
				exit 0; \
			fi; \
			sleep 1; \
		done; \
		echo "Warning: Server may not be ready yet"; \
	fi

loadtest-stop:
	@if [ -f $(LOADTEST_PID_FILE) ]; then \
		PID=$$(cat $(LOADTEST_PID_FILE)); \
		if kill -0 $$PID 2>/dev/null; then \
			echo "Stopping test server (PID: $$PID)..."; \
			kill $$PID; \
			rm -f $(LOADTEST_PID_FILE); \
			echo "Test server stopped"; \
		else \
			echo "Test server is not running"; \
			rm -f $(LOADTEST_PID_FILE); \
		fi; \
	else \
		echo "No test server PID file found"; \
	fi

loadtest-check-k6:
	@if ! command -v k6 > /dev/null; then \
		echo "Error: k6 is not installed."; \
		echo "Install k6:"; \
		echo "  macOS: brew install k6"; \
		echo "  Linux: See https://k6.io/docs/getting-started/installation/"; \
		exit 1; \
	fi

loadtest-check-server:
	@if ! curl -s $(LOADTEST_BASE_URL)/health > /dev/null 2>&1; then \
		echo "Warning: Test server is not responding at $(LOADTEST_BASE_URL)"; \
		echo "Starting test server in background..."; \
		$(MAKE) loadtest-server-bg; \
	fi

loadtest-smoke: loadtest-check-k6 loadtest-check-server
	@echo "Running smoke test..."
	@mkdir -p $(LOADTEST_RESULTS_DIR)
	@BASE_URL=$(LOADTEST_BASE_URL) k6 run loadtest/smoke_test.js

loadtest-quick: loadtest-check-k6 loadtest-check-server
	@echo "Running quick load test..."
	@mkdir -p $(LOADTEST_RESULTS_DIR)
	@BASE_URL=$(LOADTEST_BASE_URL) k6 run loadtest/quick_load_test.js

loadtest-full: loadtest-check-k6 loadtest-check-server
	@echo "Running full load test (10k users)..."
	@mkdir -p $(LOADTEST_RESULTS_DIR)
	@BASE_URL=$(LOADTEST_BASE_URL) k6 run loadtest/load_test.js

loadtest-spike: loadtest-check-k6 loadtest-check-server
	@echo "Running spike test..."
	@mkdir -p $(LOADTEST_RESULTS_DIR)
	@BASE_URL=$(LOADTEST_BASE_URL) k6 run loadtest/spike-test.js

loadtest-stress: loadtest-check-k6 loadtest-check-server
	@echo "Running stress test (20k users)..."
	@mkdir -p $(LOADTEST_RESULTS_DIR)
	@BASE_URL=$(LOADTEST_BASE_URL) k6 run loadtest/stress_test.js

loadtest-all: loadtest-check-k6 loadtest-check-server
	@echo "Running all load tests sequentially..."
	@mkdir -p $(LOADTEST_RESULTS_DIR)
	@echo "=== Smoke Test ==="
	@$(MAKE) loadtest-smoke || true
	@echo ""
	@echo "=== Quick Load Test ==="
	@$(MAKE) loadtest-quick || true
	@echo ""
	@echo "=== Full Load Test ==="
	@$(MAKE) loadtest-full || true
	@echo ""
	@echo "=== Spike Test ==="
	@$(MAKE) loadtest-spike || true
	@echo ""
	@echo "=== Stress Test ==="
	@$(MAKE) loadtest-stress || true
	@echo ""
	@echo "All tests completed. Results saved to $(LOADTEST_RESULTS_DIR)/"

loadtest-clean:
	@echo "Cleaning loadtest artifacts..."
	@rm -rf $(LOADTEST_RESULTS_DIR)
	@rm -rf $(LOADTEST_BIN_DIR)
	@echo "Loadtest artifacts cleaned"

.PHONY: ssr-build ssr-build-linux ssr-build-darwin ssr-build-windows ssr-build-all ssr-clean

# SSR App binary build configuration
SSR_BUILD_DIR = cmd/ssr-example/dist
SSR_VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
SSR_BUILD_DATE = $(shell date -u +"%Y-%m-%dT%H:%M:%SZ")
SSR_BUILD_FLAGS = -ldflags="-s -w -X 'main.buildCopyright=Copyright (c) 2024 Fluxor Framework. All Rights Reserved.' -X 'main.buildLicense=Proprietary - Unauthorized copying, modification, or distribution is prohibited.' -X 'main.buildVersion=$(SSR_VERSION)' -X 'main.buildDate=$(SSR_BUILD_DATE)'"

# Build SSR app binary for Linux (AMD64) - optimized for production
ssr-build-linux:
	@echo "Building SSR app for Linux AMD64..."
	@mkdir -p $(SSR_BUILD_DIR)
	@cd cmd/ssr-example && \
		CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
		go build $(SSR_BUILD_FLAGS) -o ../../$(SSR_BUILD_DIR)/ssr-app-linux-amd64 main.go
	@echo "✓ Binary built: $(SSR_BUILD_DIR)/ssr-app-linux-amd64"
	@ls -lh $(SSR_BUILD_DIR)/ssr-app-linux-amd64

# Build SSR app binary for macOS (ARM64 - Apple Silicon)
ssr-build-darwin:
	@echo "Building SSR app for macOS ARM64..."
	@mkdir -p $(SSR_BUILD_DIR)
	@cd cmd/ssr-example && \
		CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 \
		go build $(SSR_BUILD_FLAGS) -o ../../$(SSR_BUILD_DIR)/ssr-app-darwin-arm64 main.go
	@echo "✓ Binary built: $(SSR_BUILD_DIR)/ssr-app-darwin-arm64"
	@ls -lh $(SSR_BUILD_DIR)/ssr-app-darwin-arm64

# Build SSR app binary for macOS (AMD64 - Intel)
ssr-build-darwin-amd64:
	@echo "Building SSR app for macOS AMD64..."
	@mkdir -p $(SSR_BUILD_DIR)
	@cd cmd/ssr-example && \
		CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 \
		go build $(SSR_BUILD_FLAGS) -o ../../$(SSR_BUILD_DIR)/ssr-app-darwin-amd64 main.go
	@echo "✓ Binary built: $(SSR_BUILD_DIR)/ssr-app-darwin-amd64"
	@ls -lh $(SSR_BUILD_DIR)/ssr-app-darwin-amd64

# Build SSR app binary for Windows (AMD64)
ssr-build-windows:
	@echo "Building SSR app for Windows AMD64..."
	@mkdir -p $(SSR_BUILD_DIR)
	@cd cmd/ssr-example && \
		CGO_ENABLED=0 GOOS=windows GOARCH=amd64 \
		go build $(SSR_BUILD_FLAGS) -o ../../$(SSR_BUILD_DIR)/ssr-app-windows-amd64.exe main.go
	@echo "✓ Binary built: $(SSR_BUILD_DIR)/ssr-app-windows-amd64.exe"
	@ls -lh $(SSR_BUILD_DIR)/ssr-app-windows-amd64.exe

# Build SSR app binary for all platforms
ssr-build-all: ssr-build-linux ssr-build-darwin ssr-build-windows
	@echo ""
	@echo "✓ All binaries built successfully!"
	@echo "Output directory: $(SSR_BUILD_DIR)/"
	@ls -lh $(SSR_BUILD_DIR)/

# Build SSR app binary for current platform (default)
ssr-build:
	@echo "Building SSR app for current platform..."
	@mkdir -p $(SSR_BUILD_DIR)
	@cd cmd/ssr-example && \
		CGO_ENABLED=0 \
		go build $(SSR_BUILD_FLAGS) -o ../../$(SSR_BUILD_DIR)/ssr-app main.go
	@echo "✓ Binary built: $(SSR_BUILD_DIR)/ssr-app"
	@ls -lh $(SSR_BUILD_DIR)/ssr-app

# Clean SSR build artifacts
ssr-clean:
	@echo "Cleaning SSR build artifacts..."
	@rm -rf $(SSR_BUILD_DIR)
	@echo "SSR build artifacts cleaned"

