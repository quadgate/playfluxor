# Fluxor Load Testing

This directory contains load testing infrastructure for the Fluxor framework using [k6](https://k6.io/), a modern load testing tool.

## Overview

The load testing suite includes:
- **k6 test scripts** for various load testing scenarios
- **Go test servers** that simulate Fluxor applications
- **Performance analysis** and tuning recommendations

These tests help validate Fluxor's performance under different load conditions, identify bottlenecks, and ensure the system handles production workloads gracefully.

## Prerequisites

### Quick Setup (macOS)

For macOS users, use the automated setup script:

```bash
./loadtest/setup_mac.sh
```

This script will:
- Check and install Homebrew (if needed)
- Install k6 via Homebrew
- Install Go (if needed)
- Build test servers
- Create necessary directories
- Verify the setup

### Manual Installation

#### Install k6

k6 is required to run the load tests. Install it using one of the following methods:

#### macOS
```bash
brew install k6
```

#### Linux
```bash
# Debian/Ubuntu
sudo gpg -k
sudo gpg --no-default-keyring --keyring /usr/share/keyrings/k6-archive-keyring.gpg --keyserver hkp://keyserver.ubuntu.com:80 --recv-keys C5AD17C747E3415A3642D57D77C6C491D6AC1D69
echo "deb [signed-by=/usr/share/keyrings/k6-archive-keyring.gpg] https://dl.k6.io/deb stable main" | sudo tee /etc/apt/sources.list.d/k6.list
sudo apt-get update
sudo apt-get install k6

# Or use the installer script
sudo gpg --no-default-keyring --keyring /usr/share/keyrings/k6-archive-keyring.gpg --keyserver hkp://keyserver.ubuntu.com:80 --recv-keys C5AD17C747E3415A3642D57D77C6C491D6AC1D69
echo "deb [signed-by=/usr/share/keyrings/k6-archive-keyring.gpg] https://dl.k6.io/deb stable main" | sudo tee /etc/apt/sources.list.d/k6.list
sudo apt-get update
sudo apt-get install k6
```

#### Docker
```bash
docker pull grafana/k6
```

#### Verify Installation
```bash
k6 version
```

## Test Scripts

### 1. `smoke_test.js` - Quick Validation
**Purpose**: Fast smoke test for CI/CD pipelines  
**Configuration**: 10 VUs for 30 seconds  
**Use Case**: Quick validation that the server is responding correctly

```bash
k6 run loadtest/smoke_test.js
```

**Thresholds**:
- P95 latency < 100ms
- P99 latency < 200ms
- Error rate < 1%

### 2. `quick_load_test.js` - Scaled-Down Load Test
**Purpose**: Quick performance validation with moderate load  
**Configuration**: Ramp to 1,000 VUs over 2 minutes  
**Use Case**: Fast performance check without full load test duration

```bash
k6 run loadtest/quick_load_test.js
```

**Thresholds**:
- P95 latency < 100ms
- P99 latency < 200ms
- Error rate < 1%

**Endpoints Tested**:
- `/health` (40%)
- `/api/status` (40%)
- `/api/echo` with heavy JSON (20%)

### 3. `load_test.js` - Full Load Test
**Purpose**: Comprehensive load test simulating production traffic  
**Configuration**: Ramp to 10,000 concurrent users over 5 minutes  
**Use Case**: Validate system performance under heavy load

```bash
k6 run loadtest/load_test.js
```

**Test Phases**:
- Warm up: 30s to 100 VUs
- Ramp up: 1m to 500 VUs
- Scale up: 1m to 2,000 VUs
- Heavy load: 1m to 5,000 VUs
- Peak load: 1m to 10,000 VUs
- Sustain: 30s at 10,000 VUs
- Ramp down: 30s to 0 VUs

**Thresholds**:
- P95 latency < 200ms (health, API)
- P95 latency < 500ms (heavy JSON)
- P99 latency < 500ms
- Error rate < 0.1%

**Endpoints Tested**:
- `/health` (40%)
- `/api/status` (40%)
- `/api/echo` with heavy JSON (20%)

### 4. `spike-test.js` - Traffic Burst Test
**Purpose**: Test system resilience to sudden traffic spikes  
**Configuration**: Sudden burst from 100 to 5,000 VUs  
**Use Case**: Validate backpressure and recovery mechanisms

```bash
k6 run loadtest/spike-test.js
```

**Test Pattern**:
- Baseline: 30s at 100 VUs
- Sudden spike: 10s to 5,000 VUs
- Sustain spike: 1m at 5,000 VUs
- Recovery: 30s back to 100 VUs
- Ramp down: 30s to 0 VUs

**Thresholds**:
- P95 latency < 500ms (relaxed for spike)
- Error rate < 1% (acceptable during spike)

### 5. `stress_test.js` - Breaking Point Test
**Purpose**: Find the system's breaking point  
**Configuration**: Ramp to 20,000 VUs over 8 minutes  
**Use Case**: Identify maximum capacity and failure modes

```bash
k6 run loadtest/stress_test.js
```

**Test Phases**:
- Warm up: 1m to 1,000 VUs
- Ramp up: 2m to 5,000 VUs
- Heavy load: 2m to 10,000 VUs
- Stress: 2m to 15,000 VUs
- Breaking point: 2m to 20,000 VUs
- Recovery: 1m to 0 VUs

**Thresholds**:
- P95 latency < 1000ms (relaxed for stress test)
- Error rate < 50% (allows high error rate at peak)

**Metrics Tracked**:
- Backpressure rate (503 responses)
- Latency distribution
- Error rate by phase

## Test Servers

Two test servers are provided to run load tests against:

### 1. `test_server.go` - Fluxor-Based Server
**Purpose**: Full Fluxor framework server with all features  
**Endpoints**:
- `GET /health` - Health check
- `GET /ready` - Readiness check
- `GET /api/status` - API status
- `POST /api/echo` - Echo JSON payload

**Build and Run**:
```bash
# Build
go build -o loadtest/bin/test_server loadtest/test_server.go

# Run
./loadtest/bin/test_server
```

### 2. `simple_server.go` - Minimal FastHTTP Server
**Purpose**: Minimal server for baseline performance testing  
**Endpoints**: Same as test_server.go

**Build and Run**:
```bash
# Build
go build -o loadtest/bin/simple_server loadtest/simple_server.go

# Run
./loadtest/bin/simple_server
```

## Usage Examples

### Using Makefile Targets

The easiest way to run tests is using Makefile targets:

```bash
# Build test servers
make loadtest-build

# Run smoke test (quick validation)
make loadtest-smoke

# Run quick load test
make loadtest-quick

# Run full load test (10k users)
make loadtest-full

# Run spike test
make loadtest-spike

# Run stress test (20k users)
make loadtest-stress

# Run all tests sequentially
make loadtest-all

# Start test server in background
make loadtest-server-bg

# Stop background test server
make loadtest-stop

# Clean test results
make loadtest-clean
```

### Manual Execution

#### 1. Start Test Server

```bash
# Option 1: Use Makefile
make loadtest-server-bg

# Option 2: Run manually
go run loadtest/test_server.go
```

The server will start on `http://localhost:8080` by default.

#### 2. Run Load Test

```bash
# Set BASE_URL if testing against different server
export BASE_URL=http://localhost:8080

# Run specific test
k6 run loadtest/smoke_test.js
k6 run loadtest/load_test.js
k6 run loadtest/stress_test.js
```

#### 3. View Results

Test results are saved to:
- `loadtest/results/results.json` - Full load test results
- `loadtest/results/stress_results.json` - Stress test results
- `loadtest/results/quick_results.json` - Quick load test results

### Using Helper Scripts

```bash
# Check k6 installation
./loadtest/check_k6.sh

# Run test with automatic server management
./loadtest/run_test.sh smoke_test.js
./loadtest/run_test.sh load_test.js
```

## Interpreting Results

### k6 Output

k6 provides real-time metrics during test execution:

```
✓ health: status is 200
✓ api: status is 200
✗ heavy: status is 200

checks.........................: 95.00% ✓ 1900      ✗ 100
data_received..................: 1.2 MB 20 kB/s
data_sent......................: 850 kB 14 kB/s
http_req_duration..............: avg=45.2ms min=2.1ms med=38.5ms max=1.2s p(90)=89.3ms p(95)=156.7ms p(99)=412.8ms
http_req_failed................: 5.00%  ✓ 100       ✗ 1900
http_reqs......................: 2000    33.33/s
iteration_duration.............: avg=145.3ms min=102.1ms med=138.5ms max=1.3s p(90)=189.3ms p(95)=256.7ms p(99)=512.8ms
iterations.....................: 2000    33.33/s
vus............................: 100     min=100     max=100
vus_max........................: 100     min=100     max=100
```

**Key Metrics**:
- `http_req_duration`: Response time distribution (avg, p95, p99)
- `http_req_failed`: Failed request rate
- `http_reqs`: Total requests and requests per second
- `checks`: Success rate of assertions
- `vus`: Virtual users (concurrent connections)

### JSON Results

Test scripts save detailed results to JSON files:

```json
{
  "timestamp": "2025-01-15T10:30:00Z",
  "duration_seconds": 600,
  "vus_max": 10000,
  "requests_total": 500000,
  "requests_per_second": "833.33",
  "response_time": {
    "avg": "45.20",
    "p95": "156.70",
    "p99": "412.80"
  },
  "error_rate": "0.0500%",
  "thresholds_passed": true
}
```

### Threshold Evaluation

Each test defines performance thresholds. Results show:
- ✓ **PASS**: Threshold met
- ✗ **FAIL**: Threshold exceeded

Example:
```
thresholds:
  http_req_duration: ['p(95)<200']  ✓ PASS
  errors: ['rate<0.001']             ✗ FAIL (0.05% > 0.1%)
```

## Troubleshooting

### k6 Not Found

**Error**: `k6: command not found`

**Solution**: Install k6 using the instructions in the Prerequisites section.

```bash
# Verify installation
k6 version
```

### Server Not Responding

**Error**: `dial tcp [::1]:8080: connect: connection refused`

**Solution**: Start the test server before running tests.

```bash
# Start server
make loadtest-server-bg

# Or manually
go run loadtest/test_server.go
```

### Port Already in Use

**Error**: `bind: address already in use`

**Solution**: Either stop the existing server or use a different port.

```bash
# Find and kill process on port 8080
lsof -ti:8080 | xargs kill

# Or use different port
export BASE_URL=http://localhost:8081
# Update server code to use :8081
```

### High Error Rate

**Symptoms**: Many 503 responses or timeouts

**Possible Causes**:
1. Server capacity exceeded (backpressure active)
2. Server not running or crashed
3. Network issues

**Solutions**:
1. Check server logs for errors
2. Reduce load (use `smoke_test.js` or `quick_load_test.js`)
3. Increase server capacity (see `SIMULATED_RESULTS.md` for tuning)
4. Check system resources (CPU, memory)

### Slow Response Times

**Symptoms**: High P95/P99 latencies

**Possible Causes**:
1. Server under heavy load
2. Resource constraints (CPU, memory)
3. Network latency

**Solutions**:
1. Check server resource usage
2. Reduce concurrent users
3. Review `SIMULATED_RESULTS.md` for tuning recommendations
4. Consider horizontal scaling

## CI/CD Integration

Load tests are integrated into GitHub Actions workflows:

- `.github/workflows/loadtest.yml` - Automated load testing
- `.github/workflows/stresstest.yml` - Stress testing

Tests run automatically on:
- Push to main/develop branches
- Pull requests
- Manual workflow dispatch

See the workflow files for configuration details.

## Performance Analysis

For detailed performance analysis, tuning recommendations, and expected results, see:

- **[SIMULATED_RESULTS.md](SIMULATED_RESULTS.md)** - Comprehensive performance analysis
- **[PERFORMANCE_ENGINEERING_REPORT.md](../PERFORMANCE_ENGINEERING_REPORT.md)** - Engineering report
- **[PERFORMANCE.md](../PERFORMANCE.md)** - Performance documentation

## Best Practices

1. **Start Small**: Begin with `smoke_test.js` to verify basic functionality
2. **Gradual Increase**: Progress from quick → full → stress tests
3. **Monitor Resources**: Watch CPU, memory, and network during tests
4. **Review Logs**: Check server logs for errors or warnings
5. **Compare Results**: Track results over time to identify regressions
6. **Test Realistic Scenarios**: Match test patterns to production traffic
7. **Use Thresholds**: Set appropriate thresholds for your use case
8. **Clean Up**: Stop test servers and clean results between test runs

## Profiling Monitor Tool

The profiling monitor tool collects metrics from profiling APIs during load testing to detect anomalies like goroutine leaks, memory leaks, and metrics that don't return to idle state.

### Quick Start

```bash
# Build the monitor tool
cd loadtest
go build -o monitor_profiling monitor_profiling.go

# Run automated monitoring workflow (baseline + load + recovery)
./run_monitor.sh
```

### Manual Usage

#### 1. Collect Baseline (Idle State)

```bash
# With profiling metrics (default)
./monitor_profiling \
    -server http://localhost:8080 \
    -phase baseline \
    -duration 30s \
    -interval 1s \
    -output baseline.json

# Without profiling metrics (to test if profiling causes memory leak)
./monitor_profiling \
    -server http://localhost:8080 \
    -phase baseline \
    -duration 30s \
    -interval 1s \
    -skip-profiling \
    -output baseline_no_prof.json
```

#### 2. Run Load Test and Monitor

```bash
# Start wrk in background
wrk -t4 -c100 -d30s http://localhost:8080/ping &

# Monitor during load
./monitor_profiling \
    -phase load \
    -duration 30s \
    -interval 1s \
    -output load.json
```

#### 3. Monitor Recovery

```bash
./monitor_profiling \
    -phase recovery \
    -duration 60s \
    -interval 1s \
    -output recovery.json
```

#### 4. Analyze Results

```bash
./monitor_profiling \
    -analyze baseline.json,load.json,recovery.json \
    -output report.json
```

### Configuration

The `run_monitor.sh` script supports environment variables:

```bash
# Server URL
export SERVER_URL="http://localhost:8080"

# Monitoring durations
export BASELINE_DURATION="30s"
export LOAD_DURATION="30s"
export RECOVERY_DURATION="60s"

# Collection interval
export INTERVAL="1s"

# Output directory
export OUTPUT_DIR="./monitoring_results"

# wrk configuration
export WRK_THREADS="4"
export WRK_CONNECTIONS="100"
export WRK_DURATION="30s"
export WRK_URL="http://localhost:8080/ping"

# Run monitoring
./run_monitor.sh
```

### Metrics Collected

The monitor tool collects the following metrics from `/api/dashboard/metrics`:

- **Runtime Metrics** (always collected):
  - Goroutine count
  - Memory allocation (current, total, system)
  - GC statistics (cycles, rate)
  - Allocation rate

- **HTTP Server Metrics** (always collected):
  - Queue utilization
  - Queue capacity
  - Queued requests
  - CCU (Concurrent Users)
  - CCU utilization

- **Profiling Metrics** (collected unless `-skip-profiling` flag is used):
  - IO-bound active workers
  - CPU-bound active workers
  - Mixed work workers
  - Detected bottlenecks

### Skip Profiling Option

Use `-skip-profiling` flag to skip profiling metrics collection. This is useful to:
- Test if profiling system causes memory leaks
- Reduce monitoring overhead
- Focus on basic metrics only

Example:
```bash
# Test with profiling (default)
./monitor_profiling -phase baseline -output baseline_with_prof.json

# Test without profiling
./monitor_profiling -phase baseline -skip-profiling -output baseline_no_prof.json

# Compare results
./monitor_profiling -analyze baseline_with_prof.json,recovery_with_prof.json -output report_with_prof.json
./monitor_profiling -analyze baseline_no_prof.json,recovery_no_prof.json -output report_no_prof.json
```

### Anomaly Detection

The tool automatically detects:

1. **Goroutine Leak**: Recovery goroutine count > Baseline + 10%
2. **Memory Leak**: Recovery memory allocation > Baseline + 20%
3. **Queue Not Idle**: Queue utilization > 0 after recovery
4. **CCU Not Idle**: CCU > 0 after recovery

### Report Format

The analysis report includes:

```json
{
  "baseline": {
    "samples": 30,
    "avgGoroutines": 1023,
    "avgMemoryAlloc": 3233232,
    "avgQueueUtil": 0.0
  },
  "load": {
    "samples": 30,
    "maxGoroutines": 1500,
    "maxMemoryAlloc": 5000000,
    "maxQueueUtil": 45.5
  },
  "recovery": {
    "samples": 60,
    "finalGoroutines": 1100,
    "finalMemoryAlloc": 4000000,
    "finalQueueUtil": 0.0
  },
  "anomalies": [
    {
      "type": "goroutine_leak",
      "severity": "medium",
      "description": "Goroutine count increased by 77 (+7.5%) from baseline",
      "baseline": 1023,
      "recovery": 1100,
      "threshold": 10
    }
  ],
  "summary": {
    "status": "warning",
    "issues": 1,
    "recommendations": [
      "Investigate goroutine leak: 77 goroutines not released"
    ]
  }
}
```

### Viewing Results

```bash
# View report summary
cat monitoring_results/report.json | jq .summary

# View all anomalies
cat monitoring_results/report.json | jq .anomalies

# View phase statistics
cat monitoring_results/report.json | jq .baseline
cat monitoring_results/report.json | jq .recovery
```

### Integration with Load Tests

You can integrate profiling monitoring with k6 load tests:

```bash
# Terminal 1: Start monitoring baseline
./monitor_profiling -phase baseline -duration 30s -output baseline.json

# Terminal 2: Run k6 load test
k6 run load_test.js

# Terminal 1: Monitor recovery
./monitor_profiling -phase recovery -duration 60s -output recovery.json

# Analyze
./monitor_profiling -analyze baseline.json,recovery.json -output report.json
```

### Troubleshooting

**Server not responding**:
- Ensure the server is running: `curl http://localhost:8080/health`
- Check SERVER_URL environment variable

**No metrics collected**:
- Verify `/api/dashboard/metrics` endpoint is accessible
- Check server logs for errors

**Anomalies not detected**:
- Ensure baseline and recovery phases are collected
- Check thresholds (goroutine: 10%, memory: 20%)

## Additional Resources

- [k6 Documentation](https://k6.io/docs/)
- [k6 Examples](https://github.com/grafana/k6/tree/master/examples)
- [Fluxor Performance Documentation](../PERFORMANCE.md)
- [Fluxor Architecture](../ARCHITECTURE.md)

