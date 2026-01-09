.PHONY: help run test clean deps

help:
	@echo "Airtable Demo - Available Commands:"
	@echo ""
	@echo "  make deps      - Install dependencies"
	@echo "  make run       - Run the main application"
	@echo "  make test      - Run the test client (requires main app running)"
	@echo "  make clean     - Clean build artifacts"
	@echo ""

deps:
	@echo "Installing dependencies..."
	go mod download
	go mod tidy
	@echo "✅ Dependencies installed"

run:
	@echo "Starting Airtable Demo Application..."
	@echo ""
	@if [ -z "$$AIRTABLE_API_KEY" ]; then \
		echo "⚠️  AIRTABLE_API_KEY not set"; \
		echo "   Set it with: export AIRTABLE_API_KEY=keyXXXXXXXXXXXXXX"; \
		echo ""; \
	fi
	@if [ -z "$$AIRTABLE_BASE_ID" ]; then \
		echo "⚠️  AIRTABLE_BASE_ID not set"; \
		echo "   Set it with: export AIRTABLE_BASE_ID=appXXXXXXXXXXXXXX"; \
		echo ""; \
	fi
	go run main.go

test:
	@echo "Running test client..."
	@echo "Make sure the main application is running first!"
	@echo ""
	go run test_client.go

clean:
	@echo "Cleaning..."
	go clean
	@echo "✅ Clean complete"
