# Makefile for get-started deployment
.PHONY: build deploy deploy-service manage-service clean help

BINARY_NAME=get-started
BUILD_DIR=$(CURDIR)
REMOTE_HOST?=localhost
REMOTE_USER?=root
REMOTE_PATH?=/opt/fluxor
SERVICE_CMD?=status

help:
	@echo "Get-Started Deployment & Service Management"
	@echo ""
	@echo "Build Commands:"
	@echo "  make build                         - Build binary locally"
	@echo "  make clean                         - Remove binary"
	@echo ""
	@echo "Deployment Commands:"
	@echo "  make deploy REMOTE_HOST=<host>     - Deploy binary to server"
	@echo "  make deploy-service REMOTE_HOST=<host> - Install systemd service"
	@echo ""
	@echo "Service Management:"
	@echo "  make manage-service SERVICE_CMD=status  - Check service status"
	@echo "  make manage-service SERVICE_CMD=start   - Start service"
	@echo "  make manage-service SERVICE_CMD=restart - Restart service"
	@echo "  make manage-service SERVICE_CMD=logs    - View logs"
	@echo "  make manage-service SERVICE_CMD=logs-f  - Follow logs"
	@echo ""
	@echo "Examples:"
	@echo "  make deploy REMOTE_HOST=194.233.73.36 REMOTE_USER=root"
	@echo "  make deploy-service REMOTE_HOST=194.233.73.36 REMOTE_USER=root"
	@echo "  make manage-service SERVICE_CMD=status REMOTE_HOST=194.233.73.36"

build:
	@echo "Building $(BINARY_NAME)..."
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
		-trimpath \
		-ldflags="-s -w" \
		-o $(BINARY_NAME) \
		.
	@echo "✓ Build complete: $(BINARY_NAME)"
	@ls -lh $(BINARY_NAME)

deploy: build
	@echo "Deploying to $(REMOTE_HOST)..."
	@bash ./deploy.sh $(REMOTE_HOST) $(REMOTE_USER) $(REMOTE_PATH)

deploy-service:
	@echo "Installing systemd service on $(REMOTE_HOST)..."
	@bash ./install-service.sh $(REMOTE_HOST) $(REMOTE_USER)

manage-service:
	@bash ./manage-service.sh $(SERVICE_CMD) $(REMOTE_HOST) $(REMOTE_USER)

clean:
	@echo "Cleaning..."
	rm -f $(BINARY_NAME)
	@echo "✓ Clean complete"
