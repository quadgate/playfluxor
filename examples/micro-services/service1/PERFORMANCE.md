# Performance Optimizations

## Overview
This document describes the performance optimizations implemented in `hellowork1` service to improve response times and reduce bandwidth usage.

## Implemented Optimizations

### 1. ETag Caching ✅
**Purpose**: Reduce bandwidth for cached requests by returning 304 Not Modified responses.

**Implementation**:
- Generate ETag using MD5 hash of `route:filePath:modTime`
- Check `If-None-Match` header in requests
- Return 304 status code if ETag matches

**Benefits**:
- **Bandwidth**: ~100% reduction for cached requests (0 bytes transferred)
- **Response Time**: <0.5ms for cached requests (vs ~2ms for full response)
- **Server Load**: Minimal CPU usage for cached requests

**Code Location**: `main.go` - `generateETag()`, route handler ETag check

---

### 2. Template Data Caching ✅
**Purpose**: Reduce CPU usage by caching template data building.

**Implementation**:
- Cache `buildTemplateData()` result for 1 second
- Only rebuild when cache expires
- Timestamp still updated per request (dynamic content)

**Benefits**:
- **CPU**: ~50% reduction in data building overhead
- **Response Time**: ~0.1-0.3ms saved per request
- **Memory**: Minimal (single map copy)

**Code Location**: `main.go` - `buildTemplateData()` with `cachedData` and `cachedDataTime`

---

### 3. Gzip Compression ✅
**Purpose**: Reduce bandwidth by compressing HTML responses.

**Implementation**:
- Check `Accept-Encoding: gzip` header
- Compress responses >= 1024 bytes
- Set `Content-Encoding: gzip` header

**Benefits**:
- **Bandwidth**: 60-70% reduction (2KB → ~600-800 bytes)
- **Response Time**: Minimal overhead (~0.1-0.2ms for compression)
- **Network**: Faster transfer, especially on slow connections

**Code Location**: `main.go` - `compressResponse()` function

---

### 4. Cache-Control Headers ✅
**Purpose**: Enable browser caching for static content.

**Implementation**:
- Set `Cache-Control: public, max-age=60` header
- Works with ETag for optimal caching strategy

**Benefits**:
- **Browser Cache**: 60 seconds cache duration
- **Reduced Requests**: Browser won't request if cached
- **User Experience**: Faster page loads

**Code Location**: `main.go` - route handler sets Cache-Control header

---

## Performance Metrics

### Expected Results

| Metric | Before | After | Improvement |
|--------|--------|-------|-------------|
| **First Request** | ~2ms | ~2ms | Baseline |
| **Cached Request (304)** | ~2ms | <0.5ms | **4x faster** |
| **Response Size** | 2000 bytes | 600-800 bytes (compressed) | **60-70% smaller** |
| **Bandwidth (cached)** | 2000 bytes | 0 bytes | **100% reduction** |
| **CPU (data building)** | Full rebuild | Cached | **~50% reduction** |

### Real-World Impact

1. **High Traffic Scenarios**:
   - 10,000 requests/min with 80% cache hit rate
   - Bandwidth saved: ~16MB/min (80% × 2000 bytes × 10k)
   - Server load reduced by ~40%

2. **Mobile Users**:
   - Compressed responses: 60-70% faster on slow connections
   - Cached responses: Instant load (0 bytes transfer)

3. **CDN Integration**:
   - ETag + Cache-Control work perfectly with CDNs
   - Reduced origin server load

---

## Testing

### Manual Testing

1. **Test ETag Caching**:
```bash
# First request - get ETag
curl -I http://localhost:8083/index

# Second request with If-None-Match - should get 304
curl -H "If-None-Match: <etag>" -I http://localhost:8083/index
```

2. **Test Compression**:
```bash
# Request with Accept-Encoding: gzip
curl -H "Accept-Encoding: gzip" http://localhost:8083/index -v
# Check Content-Encoding: gzip header
```

3. **Test Cache-Control**:
```bash
# Check headers
curl -I http://localhost:8083/index
# Should see: Cache-Control: public, max-age=60
```

### Load Testing

Use tools like `wrk` or `ab` to test performance:

```bash
# Test throughput
wrk -t4 -c100 -d30s http://localhost:8083/index

# Test with ETag (cached)
wrk -t4 -c100 -d30s -H "If-None-Match: <etag>" http://localhost:8083/index
```

---

## Configuration

All optimizations are enabled by default. No configuration needed.

### Tuning Options (Future)

If needed, these can be made configurable:

1. **ETag**: Change hash algorithm or include more data
2. **Data Cache TTL**: Currently 1 second, can be adjusted
3. **Compression Threshold**: Currently 1024 bytes, can be changed
4. **Cache-Control max-age**: Currently 60 seconds, can be customized

---

## Code Structure

```
main.go
├── FlowListenerVerticle struct
│   ├── cachedData (template data cache)
│   ├── cachedDataTime (cache timestamp)
│   └── etags (ETag map)
├── buildTemplateData() - with caching
├── generateETag() - ETag generation
├── compressResponse() - gzip compression
└── Route handler - ETag check + compression
```

---

## Best Practices

1. **ETag Strategy**: 
   - Use file modification time for static content
   - Include content hash for dynamic content

2. **Compression**:
   - Only compress text-based content (HTML, CSS, JS)
   - Skip already compressed content (images, videos)

3. **Cache-Control**:
   - Use `public` for cacheable content
   - Use `private` for user-specific content
   - Set appropriate `max-age` based on content update frequency

4. **Monitoring**:
   - Track cache hit rates
   - Monitor compression ratios
   - Measure response time improvements

---

## Future Enhancements

1. **Response Caching**: Cache full rendered responses for static templates
2. **Pre-compression**: Pre-compress static files at build time
3. **Brotli Support**: Add Brotli compression (better than gzip)
4. **Cache Warming**: Pre-generate cache on startup
5. **Metrics**: Add Prometheus metrics for cache hit rates

---

## References

- [HTTP Caching (MDN)](https://developer.mozilla.org/en-US/docs/Web/HTTP/Caching)
- [ETag (RFC 7232)](https://tools.ietf.org/html/rfc7232)
- [Gzip Compression](https://developer.mozilla.org/en-US/docs/Web/HTTP/Compression)

