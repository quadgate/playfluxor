#!/bin/bash

echo "======================================"
echo "Airtable Connector Demo - Fluxor"
echo "======================================"
echo ""

# Check environment variables
if [ -z "$AIRTABLE_API_KEY" ]; then
    echo "⚠️  Warning: AIRTABLE_API_KEY is not set"
    echo "   Set it with: export AIRTABLE_API_KEY=keyXXXXXXXXXXXXXX"
    echo "   Or edit .env file and run: source .env"
    echo ""
fi

if [ -z "$AIRTABLE_BASE_ID" ]; then
    echo "⚠️  Warning: AIRTABLE_BASE_ID is not set"
    echo "   Set it with: export AIRTABLE_BASE_ID=appXXXXXXXXXXXXXX"
    echo "   Or edit .env file and run: source .env"
    echo ""
fi

echo "Building application..."
go build -o airtable-demo main.go

if [ $? -eq 0 ]; then
    echo "✅ Build successful"
    echo ""
    echo "Starting Airtable Demo..."
    echo ""
    ./airtable-demo
else
    echo "❌ Build failed"
    exit 1
fi
