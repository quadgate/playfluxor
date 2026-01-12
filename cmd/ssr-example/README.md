# SSR Example with WordPress Integration

Server-Side Rendered React application integrated with WordPress REST API.

## Features

- ✅ Server-Side Rendering (SSR) with React
- ✅ WordPress REST API integration
- ✅ Go backend with FastHTTP server
- ✅ High-performance request handling
- ✅ SEO-friendly content

## Setup

### 1. Install SSR App Dependencies

```bash
cd ssr-app
npm install
```

### 2. Build SSR App

```bash
npm run build
```

### 3. Start SSR Node.js Server

```bash
npm start
# Or for development: npm run dev
```

The SSR server will run on `http://localhost:3001`

### 4. Configure WordPress URL (Optional)

Set the WordPress site URL via environment variable:

```bash
export WORDPRESS_URL="http://194.233.73.36:9999"
```

Default: `https://wordpress.org/news` (WordPress official news)

**Example WordPress site**: `http://194.233.73.36:9999/` (See `WORDPRESS_SETUP.md` for details)

### 5. Run Go Backend

```bash
cd cmd/ssr-example
go run main.go
```

The Go server will run on `http://localhost:8080`

## API Endpoints

### WordPress API (via Go backend)

- `GET /api/wordpress/posts` - Get WordPress posts
  - Query params:
    - `page` - Page number (default: 1)
    - `per_page` - Posts per page (default: 10, max: 100)
    - `search` - Search query
  - Cache: 5 minutes (in-memory)
  - Headers: `Cache-Control: public, max-age=300`
- `GET /api/wordpress/posts/:id` - Get single post by ID
  - Cache: 5 minutes (in-memory)
  - Headers: `Cache-Control: public, max-age=300`
- `GET /api/wordpress/posts/slug/:slug` - Get single post by slug
  - Example: `/api/wordpress/posts/slug/chao-moi-nguoi`
  - Cache: 5 minutes (in-memory)
  - Headers: `Cache-Control: public, max-age=300`
- `GET /api/wordpress/categories` - Get WordPress categories
  - Cache: 30 minutes (in-memory, longer TTL since categories change less frequently)
  - Headers: `Cache-Control: public, max-age=1800`
- `GET /api/health` - Health check
- `GET /api/cache/stats` - Cache statistics
  - Returns: hits, misses, size, memory usage, hit rate
- `GET /wp-images/*` - WordPress image proxy
  - Proxies images from WordPress site
  - Cache: 24 hours (in-memory)
  - Headers: `Cache-Control: public, max-age=86400`
- `GET /wp-content/*` - WordPress content proxy (alternative route)

### Example Requests

```bash
# Get posts
curl http://localhost:8080/api/wordpress/posts?per_page=5

# Get single post
curl http://localhost:8080/api/wordpress/posts/12345

# Get categories
curl http://localhost:8080/api/wordpress/categories
```

## Architecture

```
┌─────────────┐
│   Browser  │
└─────┬──────┘
      │
      │ HTTP Request
      │
┌─────▼─────────────────┐
│  Go Backend (8080)     │
│  - FastHTTP Server     │
│  - WordPress Client     │
│  - SSR Proxy           │
└─────┬────────┬─────────┘
      │        │
      │        │ Proxy to SSR
      │        │
      │   ┌────▼────────────┐
      │   │ Node.js SSR     │
      │   │ Server (3001)   │
      │   │ - React SSR     │
      │   │ - Express       │
      │   └─────────────────┘
      │
      │ WordPress REST API
      │
┌─────▼─────────────────┐
│  WordPress Site        │
│  /wp-json/wp/v2/...    │
└────────────────────────┘
```

## How It Works

1. **Browser Request**: User visits `http://localhost:8080`
2. **Go Backend**: Receives request, proxies to Node.js SSR server
3. **SSR Server**: Renders React app server-side
4. **WordPress Data**: React app fetches posts from `/api/wordpress/posts` (handled by Go)
5. **Response**: Fully rendered HTML sent to browser
6. **Hydration**: Client-side JavaScript hydrates the React app

## Development

### Development Mode

1. Start SSR server in dev mode:
```bash
cd ssr-app
npm run dev
```

2. Start Go backend:
```bash
cd cmd/ssr-example
go run main.go
```

### Production Build

1. Build SSR app:
```bash
cd ssr-app
npm run build
npm start
```

2. Run Go backend:
```bash
cd cmd/ssr-example
go build -o ssr-example
./ssr-example
```

## Configuration

### Environment Variables

- `WORDPRESS_URL` - WordPress site URL (default: `https://wordpress.org/news`)
- `PORT` - SSR server port (default: `3001`)

### Custom WordPress Site

To use your own WordPress site:

```bash
export WORDPRESS_URL="https://your-site.com"
```

The WordPress REST API endpoint will be automatically constructed as:
`https://your-site.com/wp-json/wp/v2/posts`

## Caching

The application uses **in-memory caching** for WordPress API responses:

### Cache Configuration

- **Posts**: 5 minutes TTL
- **Categories**: 30 minutes TTL (longer since they change less frequently)
- **Cache Backend**: In-memory (thread-safe)
- **Cache Key**: SHA256 hash of endpoint + options

### Cache Benefits

- ✅ **Reduced API calls** to WordPress
- ✅ **Faster response times** for cached requests
- ✅ **Lower bandwidth usage**
- ✅ **Better performance** under load

### Cache Statistics

Check cache performance:
```bash
curl http://localhost:8080/api/cache/stats
```

Response:
```json
{
  "hits": 150,
  "misses": 25,
  "size": 10,
  "memory_usage_bytes": 524288,
  "hit_rate_percent": 85.71
}
```

### Cache Headers

API responses include HTTP cache headers:
- `Cache-Control: public, max-age=300` (posts)
- `Cache-Control: public, max-age=1800` (categories)

This allows browsers and CDNs to cache responses.

## Image Proxy

The application includes a **WordPress image proxy** to serve images from WordPress:

### Image Proxy Features

- ✅ **Proxy WordPress images** - Serve images from WordPress site
- ✅ **Image caching** - Cache images for 24 hours
- ✅ **Automatic content-type detection** - Detects image type from extension
- ✅ **Cache headers** - Sets proper cache headers for browser/CDN caching

### Image Proxy Routes

- `/wp-images/*` - Main image proxy route
- `/wp-content/*` - Alternative route (also supported)

### Usage Example

```bash
# Proxy a WordPress image
curl http://localhost:8080/wp-images/wp-content/uploads/2024/01/image.jpg

# Or use /wp-content route
curl http://localhost:8080/wp-content/uploads/2024/01/image.jpg
```

### How It Works

1. Request comes in for `/wp-images/wp-content/uploads/2024/01/image.jpg`
2. Proxy checks cache first (24-hour TTL)
3. If not cached, fetches from WordPress site
4. Stores in cache and returns image
5. Subsequent requests served from cache

### Image URLs in WordPress Posts

WordPress REST API returns image URLs that point to the WordPress site. The image proxy allows you to:
- Serve images through your Go backend
- Cache images for better performance
- Avoid CORS issues (if needed)
- Add authentication/rate limiting (if needed)

## Notes

- WordPress REST API is public by default (no authentication required for reading posts)
- For private WordPress sites, you may need to configure authentication
- The Go backend caches WordPress responses in-memory (5min for posts, 30min for categories)
- Images are cached for 24 hours (longer than posts since they change less frequently)
- SSR server renders React components on the server for fast initial load
- Cache is cleared automatically when entries expire (TTL-based)
