#!/bin/bash
# Docker push script for quadgate_io
# Builds and pushes Docker image to registry
# Usage: ./docker-push.sh <registry_url> [tag] [dockerfile_path]

set -e

# Configuration
REGISTRY="${1:-docker.io}"
USERNAME="${DOCKER_USERNAME:-}"
NAMESPACE="${DOCKER_NAMESPACE:-fluxor}"
IMAGE_NAME="quadgate_io"
TAG="${2:-latest}"
DOCKERFILE="${3:-./Dockerfile}"
PROJECT_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"

# Color output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Functions
log_info() {
    echo -e "${BLUE}[INFO]${NC} $1"
}

log_success() {
    echo -e "${GREEN}[SUCCESS]${NC} $1"
}

log_warning() {
    echo -e "${YELLOW}[WARNING]${NC} $1"
}

log_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

# Validate arguments
if [ -z "$REGISTRY" ]; then
    log_error "Registry URL required"
    echo "Usage: $0 <registry_url> [tag] [dockerfile_path]"
    echo "Examples:"
    echo "  $0 docker.io my-registry/fluxor:v1.0"
    echo "  $0 gcr.io/my-project fluxor:latest"
    echo "  $0 localhost:5000 quadgate_io:dev"
    exit 1
fi

# Build full image reference
if [[ $REGISTRY == *"/"* ]]; then
    # Full path provided (e.g., my-registry/fluxor)
    IMAGE_REFERENCE="${REGISTRY}:${TAG}"
else
    # Registry URL provided
    IMAGE_REFERENCE="${REGISTRY}/${NAMESPACE}/${IMAGE_NAME}:${TAG}"
fi

log_info "============================================"
log_info "Docker Image Push Script"
log_info "============================================"
log_info "Registry: $REGISTRY"
log_info "Image: $IMAGE_REFERENCE"
log_info "Dockerfile: $DOCKERFILE"
log_info "Project Root: $PROJECT_ROOT"

# Step 1: Verify Dockerfile exists
if [ ! -f "$DOCKERFILE" ]; then
    log_error "Dockerfile not found: $DOCKERFILE"
    exit 1
fi
log_success "Dockerfile verified"

# Step 2: Check Docker daemon
if ! docker info > /dev/null 2>&1; then
    log_error "Docker daemon not running"
    exit 1
fi
log_success "Docker daemon running"

# Step 3: Login to registry (if credentials provided)
if [ ! -z "$DOCKER_USERNAME" ] && [ ! -z "$DOCKER_PASSWORD" ]; then
    log_info "Logging into registry..."
    echo "$DOCKER_PASSWORD" | docker login -u "$DOCKER_USERNAME" --password-stdin "$REGISTRY" 2>/dev/null
    log_success "Registry login successful"
elif [[ $REGISTRY == "docker.io" ]] || [[ $REGISTRY == "ghcr.io" ]] || [[ $REGISTRY == "gcr.io"* ]]; then
    log_warning "No credentials provided. Image will be pushed to public/existing credentials."
fi

# Step 4: Build image
log_info "Building Docker image: $IMAGE_REFERENCE..."
docker build \
    -f "$DOCKERFILE" \
    -t "$IMAGE_REFERENCE" \
    --build-arg BUILD_DATE="$(date -u +'%Y-%m-%dT%H:%M:%SZ')" \
    --build-arg VCS_REF="$(cd $PROJECT_ROOT && git rev-parse --short HEAD 2>/dev/null || echo 'unknown')" \
    "$PROJECT_ROOT"

if [ $? -ne 0 ]; then
    log_error "Docker build failed"
    exit 1
fi
log_success "Docker image built"

# Step 5: Get image size
IMAGE_SIZE=$(docker images --format "{{.Size}}" "$IMAGE_REFERENCE")
log_info "Image size: $IMAGE_SIZE"

# Step 6: Push image
log_info "Pushing image to $REGISTRY..."
if docker push "$IMAGE_REFERENCE"; then
    log_success "Image pushed successfully"
else
    log_error "Push failed. Check credentials and registry connectivity."
    exit 1
fi

# Step 7: Show deployment info
echo ""
log_success "============================================"
log_success "Docker Image Ready for Deployment"
log_success "============================================"
echo ""
log_info "Image: $IMAGE_REFERENCE"
log_info "Size: $IMAGE_SIZE"
echo ""
log_info "Quick start on remote server:"
echo "  docker pull $IMAGE_REFERENCE"
echo "  docker run -d --name fluxor-quadgate_io \\"
echo "    -p 8080:8080 \\"
echo "    -v /etc/fluxor/config.json:/app/config.json \\"
echo "    $IMAGE_REFERENCE"
echo ""
log_info "Or with docker-compose:"
echo "  services:"
echo "    quadgate_io:"
echo "      image: $IMAGE_REFERENCE"
echo "      ports:"
echo "        - '8080:8080'"
echo "      volumes:"
echo "        - /etc/fluxor/config.json:/app/config.json"
