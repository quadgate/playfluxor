# WordPress Setup Guide

Hướng dẫn cấu hình SSR app với WordPress site.

## WordPress Site: http://194.233.73.36:9999/

WordPress site này đã được kiểm tra và REST API đang hoạt động tốt.

### Test WordPress REST API

```bash
# Test REST API
curl "http://194.233.73.36:9999/wp-json/wp/v2/posts?per_page=1"

# Test categories
curl "http://194.233.73.36:9999/wp-json/wp/v2/categories"
```

## Cấu hình SSR App

### Cách 1: Sử dụng Environment Variable (Recommended)

```bash
# Set WordPress URL
export WORDPRESS_URL="http://194.233.73.36:9999"

# Run SSR app
cd cmd/ssr-example
go run main.go
```

### Cách 2: Sử dụng trong Code

Chỉnh sửa `cmd/ssr-example/main.go`:

```go
// Thay đổi từ:
v.wpBaseURL = os.Getenv("WORDPRESS_URL")
if v.wpBaseURL == "" {
    v.wpBaseURL = "https://wordpress.org/news"
}

// Thành:
v.wpBaseURL = os.Getenv("WORDPRESS_URL")
if v.wpBaseURL == "" {
    v.wpBaseURL = "http://194.233.73.36:9999" // Your WordPress site
}
```

## Test Endpoints

Sau khi start server:

```bash
# Get posts
curl "http://localhost:8080/api/wordpress/posts?per_page=5"

# Get single post by ID
curl "http://localhost:8080/api/wordpress/posts/1"

# Get single post by slug
curl "http://localhost:8080/api/wordpress/posts/slug/chao-moi-nguoi"

# Get categories
curl "http://localhost:8080/api/wordpress/categories"

# Health check
curl "http://localhost:8080/api/health"

# Cache stats
curl "http://localhost:8080/api/cache/stats"
```

## Image Proxy

WordPress images sẽ được proxy qua:

```bash
# Proxy WordPress image
curl "http://localhost:8080/wp-images/wp-content/uploads/2024/01/image.jpg"

# Or use /wp-content route
curl "http://localhost:8080/wp-content/uploads/2024/01/image.jpg"
```

## Current WordPress Content

- **Site**: http://194.233.73.36:9999/
- **REST API**: http://194.233.73.36:9999/wp-json/
- **Posts**: 1 post ("Chào tất cả mọi người!")
- **Status**: Active ✅

## Notes

- WordPress REST API đang hoạt động bình thường
- Images sẽ được proxy và cache (24 hours)
- Posts sẽ được cache (5 minutes)
- Categories sẽ được cache (30 minutes)
