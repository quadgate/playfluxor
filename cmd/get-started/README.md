# HelloWork - High-Performance HTTPS Server

A high-performance HTTPS/TLS server example for the trusted domain `gitvn.com`, built with Fluxor's pkg/web module. Designed to handle **50k+ RPS** with HTTPS encryption.

## Features

- **High-Performance TLS**: Uses fasthttp with TLS 1.2/1.3 for secure, high-throughput connections
- **50k+ RPS Capable**: Optimized configuration for high request rates
- **Backpressure Control**: Built-in queue management and CCU-based limiting
- **Fail-Fast Design**: Immediate error detection and response
- **Metrics Endpoint**: Real-time server metrics for monitoring
- **Configurable Workers**: Tune for your hardware and workload

## Quick Start

### 1. Generate TLS Certificates

For development/testing, generate self-signed certificates:

```bash
cd cmd/hellowork
chmod +x generate_certs.sh
./generate_certs.sh
```

For production, obtain certificates from a trusted CA (e.g., Let's Encrypt):

```bash
# Using certbot for Let's Encrypt
certbot certonly --standalone -d gitvn.com
cp /etc/letsencrypt/live/gitvn.com/fullchain.pem certs/gitvn.com.crt
cp /etc/letsencrypt/live/gitvn.com/privkey.pem certs/gitvn.com.key
```

### 2. Build the Server

```bash
# From project root
go build -o bin/hellowork ./cmd/hellowork

# Or from cmd/hellowork directory
go build -o hellowork .
```

### 3. Run the Server

```bash
# With default config (requires sudo for port 443)
sudo ./hellowork

# With custom config
./hellowork config.json

# HTTP-only mode (modify config.json with tls.enabled=false)
./hellowork
```

### 4. Test the Server

```bash
# Health check
curl -k https://localhost:443/health

# Ping (minimal latency)
curl -k https://localhost:443/ping

# Server metrics
curl -k https://localhost:443/metrics

# Server info
curl -k https://localhost:443/info
```

## Configuration

Configuration is stored in `config.json`:

```json
{
  "server": {
    "addr": ":443",
    "maxCCU": 100000,
    "utilizationPercent": 67,
    "workers": 500,
    "maxQueue": 50000,
    "readTimeoutSec": 10,
    "writeTimeoutSec": 10,
    "maxConns": 100000,
    "readBufferSize": 8192,
    "writeBufferSize": 8192
  },
  "tls": {
    "enabled": true,
    "certFile": "certs/gitvn.com.crt",
    "keyFile": "certs/gitvn.com.key",
    "domain": "gitvn.com"
  },
  "metrics": {
    "enabled": true,
    "intervalSec": 10
  },
  "service": {
    "name": "hellowork",
    "version": "1.0.0"
  }
}
```

### Configuration Options

| Option | Description | Default |
|--------|-------------|---------|
| `server.addr` | Server listen address | `:443` |
| `server.maxCCU` | Maximum concurrent users | `100000` |
| `server.utilizationPercent` | Target utilization (67% recommended) | `67` |
| `server.workers` | Number of worker goroutines | `500` |
| `server.maxQueue` | Maximum request queue size | `50000` |
| `tls.enabled` | Enable HTTPS/TLS | `true` |
| `tls.certFile` | Path to TLS certificate | `certs/gitvn.com.crt` |
| `tls.keyFile` | Path to TLS private key | `certs/gitvn.com.key` |
| `tls.domain` | Domain name for logging | `gitvn.com` |

## API Endpoints

| Endpoint | Method | Description |
|----------|--------|-------------|
| `/` | GET | Root endpoint |
| `/health` | GET | Health check with uptime |
| `/ping` | GET | Minimal latency response |
| `/metrics` | GET | Server metrics and statistics |
| `/info` | GET | Server and TLS information |
| `/echo` | POST | Echo back request body |
| `/benchmark/:size` | GET | Generate response (small/medium/large) |

## Performance Tuning

### For 50k+ RPS with HTTPS:

1. **System Limits**: Increase file descriptor limits
   ```bash
   ulimit -n 100000
   ```

2. **TCP Tuning** (Linux):
   ```bash
   sysctl -w net.core.somaxconn=65535
   sysctl -w net.ipv4.tcp_max_syn_backlog=65535
   sysctl -w net.ipv4.ip_local_port_range="1024 65535"
   ```

3. **GOMAXPROCS**: Set to number of CPU cores (automatic)

4. **TLS Session Resumption**: Enabled by default in Go's TLS implementation

### Recommended Hardware for 50k+ RPS:

- CPU: 8+ cores
- RAM: 16GB+
- Network: 10Gbps+
- SSD storage for certificates

## Load Testing

Test with k6:

```bash
# Install k6
# macOS: brew install k6
# Linux: snap install k6

# Create test script
cat > loadtest.js << 'EOF'
import http from 'k6/http';
import { check } from 'k6';

export const options = {
  stages: [
    { duration: '30s', target: 1000 },
    { duration: '1m', target: 5000 },
    { duration: '30s', target: 10000 },
    { duration: '1m', target: 10000 },
    { duration: '30s', target: 0 },
  ],
  insecureSkipTLSVerify: true,
};

export default function () {
  const res = http.get('https://localhost:443/ping');
  check(res, {
    'status is 200': (r) => r.status === 200,
    'response is pong': (r) => r.body === 'pong',
  });
}
EOF

# Run test
k6 run loadtest.js
```

## TLS Configuration

The server uses secure TLS defaults:

- **Minimum Version**: TLS 1.2
- **Maximum Version**: TLS 1.3
- **Cipher Suites**: Modern, secure ciphers only
  - TLS_AES_128_GCM_SHA256
  - TLS_AES_256_GCM_SHA384
  - TLS_CHACHA20_POLY1305_SHA256
  - TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256
  - TLS_ECDHE_RSA_WITH_AES_256_GCM_SHA384

### Certificate Verification

For production:
1. Use certificates from a trusted CA
2. Enable OCSP stapling
3. Configure HSTS headers
4. Use certificate pinning where appropriate

## Architecture

```
┌─────────────────────────────────────────────────────────────────┐
│                    HelloHTTPSVerticle                           │
├─────────────────────────────────────────────────────────────────┤
│                                                                 │
│  ┌─────────────┐    ┌─────────────┐    ┌─────────────────────┐ │
│  │   TLS       │    │  fasthttp   │    │    Backpressure     │ │
│  │  Handshake  │───▶│   Server    │───▶│    Controller       │ │
│  └─────────────┘    └─────────────┘    └─────────────────────┘ │
│         │                  │                     │              │
│         ▼                  ▼                     ▼              │
│  ┌─────────────┐    ┌─────────────┐    ┌─────────────────────┐ │
│  │   Secure    │    │   Request   │    │      Worker         │ │
│  │  Connection │───▶│    Queue    │───▶│       Pool          │ │
│  └─────────────┘    └─────────────┘    └─────────────────────┘ │
│                            │                     │              │
│                            ▼                     ▼              │
│                     ┌─────────────┐    ┌─────────────────────┐ │
│                     │   Router    │    │      Metrics        │ │
│                     │  (FastRouter)│    │    Collection       │ │
│                     └─────────────┘    └─────────────────────┘ │
│                            │                                    │
│                            ▼                                    │
│                     ┌─────────────┐                            │
│                     │  Handlers   │                            │
│                     └─────────────┘                            │
│                                                                 │
└─────────────────────────────────────────────────────────────────┘
```

## Troubleshooting

### "Permission denied" on port 443
```bash
sudo ./hellowork
# Or use a non-privileged port (e.g., :8443)
```

### Certificate errors
```bash
# Check certificate validity
openssl x509 -in certs/gitvn.com.crt -noout -dates

# Test TLS connection
openssl s_client -connect localhost:443 -servername gitvn.com
```

### High latency under load
1. Increase workers: `"workers": 1000`
2. Increase queue: `"maxQueue": 100000`
3. Check system file descriptor limits
4. Enable TCP keepalive

## License

MIT License - See [LICENSE.md](../../LICENSE.md)
