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

