# URL Shortener Service

A high-performance URL shortener service with basic analytics, built with Go and the Fluxor framework.

> **Location:** This example is located in `examples/url-shortener/`

## Features

- ✅ **URL Shortening**: Create short URLs from long URLs
- ✅ **Custom Codes**: Support for custom short codes
- ✅ **Analytics**: Track clicks, unique IPs, and access patterns
- ✅ **Fast Redirects**: Efficient URL redirection with click tracking
- ✅ **Health Checks**: Built-in health check endpoint
- ✅ **Dockerized**: Ready-to-use Docker container
- ✅ **Kubernetes Ready**: Complete K8s manifests included
- ✅ **CI/CD**: GitHub Actions for linting and testing

## Technical Specifications

### Architecture
- **Language**: Go 1.24
- **Framework**: PlayFluxor (event-driven runtime)
- **HTTP Server**: FastHTTP (valyala/fasthttp)
- **Database**: SQLite (can be easily switched to PostgreSQL)
- **Storage**: File-based SQLite database

### API Endpoints

#### `POST /api/shorten`
Create a short URL from a long URL.

**Request:**
```json
{
  "url": "https://example.com/very/long/url",
  "custom_code": "optional-custom-code"
}
```

**Response:**
```json
{
  "short_url": "http://localhost:8080/abc12345",
  "original_url": "https://example.com/very/long/url"
}
```

#### `GET /:code`
Redirect to the original URL. Automatically tracks clicks.

**Response:** HTTP 302 Redirect

#### `GET /api/analytics/:code`
Get analytics for a short URL.

**Response:**
```json
{
  "short_code": "abc12345",
  "original_url": "https://example.com/very/long/url",
  "created_at": "2024-01-01T00:00:00Z",
  "total_clicks": 42,
  "unique_ips": 15,
  "clicks": [
    {
      "id": 1,
      "short_code": "abc12345",
      "ip_address": "127.0.0.1",
      "user_agent": "Mozilla/5.0...",
      "clicked_at": "2024-01-01T00:00:00Z"
    }
  ]
}
```

#### `GET /health`
Health check endpoint.

**Response:**
```json
{
  "status": "UP",
  "service": "url-shortener"
}
```

## Prerequisites

- Go 1.24 or later
- Docker (optional, for containerized deployment)
- Kubernetes cluster (optional, for K8s deployment)

## Local Development

### Running Locally

1. **Clone the repository:**
```bash
cd examples/url-shortener
```

2. **Set environment variables (optional):**
```bash
export PORT=8080
export DB_PATH=urlshortener.db
export BASE_URL=http://localhost:8080
```

3. **Run the service:**
```bash
go run .
```

Or build and run:
```bash
go build -o url-shortener .
./url-shortener
```

The service will start on `http://localhost:8080`

### Testing

From the `examples/url-shortener` directory, run the test suite:
```bash
go test -v ./...
```

Run tests with coverage:
```bash
go test -v -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```

### Example Usage

**Shorten a URL:**
```bash
curl -X POST http://localhost:8080/api/shorten \
  -H "Content-Type: application/json" \
  -d '{"url": "https://example.com/very/long/url"}'
```

**Access the short URL:**
```bash
curl -L http://localhost:8080/abc12345
```

**Get analytics:**
```bash
curl http://localhost:8080/api/analytics/abc12345
```

## Docker Deployment

### Build the Docker Image

From the repository root:
```bash
docker build -f examples/url-shortener/Dockerfile -t url-shortener:latest .
```

**Note:** The Dockerfile expects the build context to be the repository root, and it builds from `./cmd/url-shortener`. If your code is in `examples/url-shortener`, you may need to update the Dockerfile build command to `./examples/url-shortener` instead.

Alternatively, build from the `examples/url-shortener` directory with a custom Dockerfile that uses the correct path.

### Run with Docker

```bash
docker run -d \
  -p 8080:8080 \
  -e PORT=8080 \
  -e BASE_URL=http://localhost:8080 \
  -v $(pwd)/examples/url-shortener/data:/data \
  --name url-shortener \
  url-shortener:latest
```

### Docker Compose (Optional)

Create a `docker-compose.yml` in `examples/url-shortener`:

```yaml
version: '3.8'
services:
  url-shortener:
    build:
      context: ../..
      dockerfile: examples/url-shortener/Dockerfile
    ports:
      - "8080:8080"
    environment:
      - PORT=8080
      - BASE_URL=http://localhost:8080
      - DB_PATH=/data/urlshortener.db
    volumes:
      - ./data:/data
    restart: unless-stopped
```

Run with:
```bash
cd examples/url-shortener
docker-compose up -d
```

## Kubernetes Deployment

### Prerequisites

- Kubernetes cluster (v1.20+)
- kubectl configured
- Storage class for PersistentVolumeClaim (optional)

### Deploy to Kubernetes

1. **Update ConfigMap** with your domain:
```bash
# Edit examples/url-shortener/k8s/configmap.yaml and set base-url
kubectl apply -f examples/url-shortener/k8s/configmap.yaml
```

2. **Create PersistentVolumeClaim:**
```bash
kubectl apply -f examples/url-shortener/k8s/pvc.yaml
```

3. **Deploy the application:**
```bash
kubectl apply -f examples/url-shortener/k8s/deployment.yaml
kubectl apply -f examples/url-shortener/k8s/service.yaml
```

4. **Optional: Deploy Ingress:**
```bash
# Edit examples/url-shortener/k8s/ingress.yaml with your domain
kubectl apply -f examples/url-shortener/k8s/ingress.yaml
```

### Verify Deployment

```bash
# Check pods
kubectl get pods -l app=url-shortener

# Check service
kubectl get svc url-shortener

# Check logs
kubectl logs -l app=url-shortener -f
```

### Scaling

Scale the deployment:
```bash
kubectl scale deployment url-shortener --replicas=5
```

**Note:** When scaling, each pod will have its own database file. For production, consider:
- Using a shared database (PostgreSQL)
- Using a distributed storage solution
- Implementing database replication

## Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `PORT` | HTTP server port | `8080` |
| `DB_PATH` | Path to SQLite database file | `urlshortener.db` |
| `BASE_URL` | Base URL for short links | `http://localhost:8080` |

## Database Schema

### URLs Table
```sql
CREATE TABLE urls (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    short_code TEXT NOT NULL UNIQUE,
    original_url TEXT NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);
```

### Clicks Table
```sql
CREATE TABLE clicks (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    short_code TEXT NOT NULL,
    ip_address TEXT,
    user_agent TEXT,
    clicked_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (short_code) REFERENCES urls(short_code) ON DELETE CASCADE
);
```

## Production Considerations

### Database
For production, consider switching to PostgreSQL:

1. Update `examples/url-shortener/main.go` to use PostgreSQL driver
2. Update connection string
3. Update SQL queries if needed (SQLite and PostgreSQL have minor differences)

### Performance
- The service uses FastHTTP for high performance
- SQLite is suitable for moderate traffic
- For high traffic, use PostgreSQL with connection pooling
- Consider adding Redis for caching frequently accessed URLs

### Security
- Add rate limiting to prevent abuse
- Validate and sanitize input URLs
- Implement authentication for analytics endpoints
- Use HTTPS in production
- Add CORS headers if needed

### Monitoring
- Health check endpoint: `/health`
- Add Prometheus metrics (can extend with Fluxor's observability package)
- Set up logging aggregation
- Monitor database size and performance

## CI/CD

GitHub Actions workflow (`.github/workflows/ci.yml`) includes:
- **Linting**: golangci-lint
- **Testing**: Unit tests with coverage
- **Building**: Binary and Docker image builds

The workflow runs on:
- Push to main/master/develop branches
- Pull requests to main/master/develop branches

**Note:** The CI/CD workflow should be configured to build from `examples/url-shortener` directory.

## Troubleshooting

### Database Locked
If you see "database is locked" errors:
- Ensure only one instance is writing to the database
- For multiple instances, use PostgreSQL or a distributed database

### Port Already in Use
```bash
# Find process using port 8080
lsof -i :8080

# Kill the process or use a different port
export PORT=8081
```

### Kubernetes Pods Not Starting
```bash
# Check pod status
kubectl describe pod <pod-name>

# Check logs
kubectl logs <pod-name>

# Check PVC
kubectl get pvc
```

## License

This project is part of the Fluxor framework.

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests
5. Ensure linting passes
6. Submit a pull request

## Support

For issues and questions, please open an issue in the repository.

HappyCoding

