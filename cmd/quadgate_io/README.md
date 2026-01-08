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
sudo ./quadgate_io

# With custom config
./quadgate_io config.json

# High-throughput IO-bound mode (recommended for load testing)
./quadgate_io config.high-throughput.json

# Target RPS mode
./quadgate_io config.target-rps.json

# HTTP-only mode (modify config.json with tls.enabled=false)
./quadgate_io
```

### 4. Test the Server

```bash
# Health check
curl http://localhost:8080/health

# Ping (minimal latency)
curl http://localhost:8080/ping

# Server metrics (built-in endpoint)
curl http://localhost:8080/metrics | jq

# Custom metrics endpoint (with more details)
curl http://localhost:8080/metrics | jq '.server'
```

## Configuration

Configuration is stored in `config.json`. The server supports multiple configuration modes:

### Configuration Modes

| Mode | Description | Workers | Queue | Use Case |
|------|-------------|---------|-------|----------|
| `"default"` | Default config (100 workers, 10k queue) | 100 | 10000 | General purpose |
| `"high-throughput"` | High-throughput IO-bound (2000 workers, 50k queue) | 2000 | 50000 | High RPS IO-bound |
| `"target-rps"` | Calculate from target RPS and latency | Auto | Auto | Specific RPS target |
| `"custom"` | Use values from config file | Custom | Custom | Full control |

### Example Configurations

#### 1. High-Throughput IO-Bound (Recommended for Load Testing)

```json
{
  "server": {
    "configMode": "high-throughput",
    "addr": ":8080",
    "readTimeoutSec": 10,
    "writeTimeoutSec": 10
  },
  "tls": {
    "enabled": false
  },
  "metrics": {
    "enabled": true,
    "intervalSec": 5
  }
}
```

**Usage:**
```bash
./quadgate_io config.high-throughput.json
```

#### 2. Target RPS Mode

```json
{
  "server": {
    "configMode": "target-rps",
    "targetRPS": 100000,
    "avgLatencyMs": 10,
    "addr": ":8080"
  },
  "tls": {
    "enabled": false
  }
}
```

**Usage:**
```bash
./quadgate_io config.target-rps.json
```

#### 3. Custom Configuration

```json
{
  "server": {
    "configMode": "custom",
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
| `server.configMode` | Configuration mode: "default", "high-throughput", "target-rps", "custom" | `"custom"` |
| `server.targetRPS` | Target RPS (for target-rps mode) | `100000` |
| `server.avgLatencyMs` | Average latency in ms (for target-rps mode) | `10` |
| `server.addr` | Server listen address | `:443` |
| `server.maxCCU` | Maximum concurrent users | `100000` |
| `server.utilizationPercent` | Target utilization (67% recommended) | `67` |
| `server.workers` | Number of worker goroutines (for custom mode) | `500` |
| `server.maxQueue` | Maximum request queue size (for custom mode) | `50000` |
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

### For IO-Bound High RPS (CPU Low, RPS Low):

**Symptoms:**
- CPU utilization low (1-2 cores, 10-30%)
- RPS not reaching target
- Network bottleneck unknown

**Solution:**

1. **Use High-Throughput Config:**
   ```bash
   ./quadgate_io config.high-throughput.json
   ```

2. **Check System Limits:**
   ```bash
   # Run system limits check
   ../../scripts/check_system_limits.sh
   
   # Increase file descriptors
   ulimit -n 100000
   ```

3. **Monitor Metrics:**
   ```bash
   # Check metrics endpoint
   curl http://localhost:8080/metrics | jq
   
   # Watch for:
   # - queue.utilization > 90% → increase queue size
   # - requests.rejected > 0 → backpressure rejecting
   # - ccu.utilization > 90% → increase capacity
   ```

4. **TCP Tuning** (Linux):
   ```bash
   sysctl -w net.core.somaxconn=4096
   sysctl -w net.ipv4.tcp_max_syn_backlog=4096
   ```

5. **For 50k+ RPS with HTTPS:**

   - Use `"configMode": "high-throughput"` or `"target-rps"`
   - Increase system file descriptor limits
   - Monitor `/metrics` endpoint for bottlenecks
   - GOMAXPROCS: Set to number of CPU cores (automatic)
   - TLS Session Resumption: Enabled by default in Go's TLS implementation

See [IO-Bound Optimization Guide](../../pkg/web/IO_BOUND_OPTIMIZATION.md) for detailed troubleshooting.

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
