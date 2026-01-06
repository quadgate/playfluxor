# Deployment Guide - Get-Started

This directory includes scripts and tools for deploying the get-started binary to production servers.

## Quick Start

### Option 1: Direct Binary Deployment (SSH)

**Requirements:** SSH access to server, scp available

```bash
# Deploy to server (default config)
./deploy.sh ubuntu@example.com

# Deploy with custom remote path
./deploy.sh ubuntu@example.com ubuntu /opt/fluxor

# Using make
make deploy REMOTE_HOST=ubuntu@example.com REMOTE_PATH=/opt/fluxor
```

The `deploy.sh` script:
1. ✓ Builds optimized binary locally (`CGO_ENABLED=0 GOOS=linux`)
2. ✓ Creates remote directory structure
3. ✓ Backs up existing binary
4. ✓ Transfers binary via SCP
5. ✓ Sets proper permissions
6. ✓ Syncs configuration files
7. ✓ Runs health checks

### Option 2: Docker Image Deployment

**Requirements:** Docker daemon running, registry credentials (optional)

```bash
# Push to Docker Hub
./docker-push.sh docker.io fluxor/get-started:v1.0

# Push to GCR
./docker-push.sh gcr.io/my-project:latest

# Push to private registry
./docker-push.sh registry.company.com:5000/get-started:latest

# Using make
make docker-push REGISTRY=docker.io TAG=v1.0
```

The `docker-push.sh` script:
1. ✓ Verifies Docker daemon
2. ✓ Authenticates to registry (if credentials provided)
3. ✓ Builds optimized image
4. ✓ Tags image appropriately
5. ✓ Pushes to registry
6. ✓ Displays deployment instructions

### Option 3: Systemd Service (Linux)

Create `/etc/systemd/system/fluxor-get-started.service`:

```ini
[Unit]
Description=Fluxor Get-Started Service
After=network.target
StartLimitIntervalSec=0

[Service]
Type=simple
Restart=always
RestartSec=10
User=fluxor
WorkingDirectory=/opt/fluxor
ExecStart=/opt/fluxor/get-started /opt/fluxor/config.json
StandardOutput=journal
StandardError=journal
SyslogIdentifier=fluxor-get-started

# Resource limits
LimitNOFILE=100000
LimitNPROC=100000

[Install]
WantedBy=multi-user.target
```

Deploy and manage:

```bash
# Deploy binary first
./deploy.sh ubuntu@server.com ubuntu /opt/fluxor

# On server:
sudo systemctl daemon-reload
sudo systemctl enable fluxor-get-started
sudo systemctl start fluxor-get-started
sudo systemctl status fluxor-get-started

# Check logs
sudo journalctl -u fluxor-get-started -f
```

### Option 4: Kubernetes Deployment

Create deployment manifest (e.g., `get-started-deployment.yaml`):

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: fluxor-get-started
  namespace: default
spec:
  replicas: 3
  selector:
    matchLabels:
      app: get-started
  template:
    metadata:
      labels:
        app: get-started
    spec:
      containers:
      - name: get-started
        image: docker.io/fluxor/get-started:latest
        imagePullPolicy: Always
        ports:
        - containerPort: 8080
          name: http
        env:
        - name: CONFIG_PATH
          value: /etc/fluxor/config.json
        volumeMounts:
        - name: config
          mountPath: /etc/fluxor
        livenessProbe:
          httpGet:
            path: /health
            port: 8080
          initialDelaySeconds: 5
          periodSeconds: 10
        readinessProbe:
          httpGet:
            path: /health
            port: 8080
          initialDelaySeconds: 5
          periodSeconds: 5
        resources:
          requests:
            memory: "128Mi"
            cpu: "100m"
          limits:
            memory: "512Mi"
            cpu: "500m"
      volumes:
      - name: config
        configMap:
          name: get-started-config

---
apiVersion: v1
kind: ConfigMap
metadata:
  name: get-started-config
data:
  config.json: |
    {
      "server": {
        "addr": ":8080",
        "maxCCU": 10000,
        "workers": 100,
        "maxQueue": 5000
      },
      "tls": {
        "enabled": false
      }
    }

---
apiVersion: v1
kind: Service
metadata:
  name: fluxor-get-started-service
spec:
  type: LoadBalancer
  selector:
    app: get-started
  ports:
  - port: 80
    targetPort: 8080
```

Deploy to Kubernetes:

```bash
kubectl apply -f get-started-deployment.yaml
kubectl get deployment fluxor-get-started
kubectl logs deployment/fluxor-get-started
```

## Configuration Management

### Local Configuration
- `config.json` - Default HTTP configuration
- `config.docker.json` - Docker container configuration (TLS disabled)

### Remote Configuration Strategy

1. **First deployment:** Push config.json.new, review, then activate
   ```bash
   ssh user@host "cat /opt/fluxor/config.json.new"
   ssh user@host "mv /opt/fluxor/config.json.new /opt/fluxor/config.json"
   ```

2. **Update existing:** Keep backup before updating
   ```bash
   ssh user@host "cp /opt/fluxor/config.json /opt/fluxor/config.json.backup"
   scp config.json user@host:/opt/fluxor/config.json
   ```

3. **Rollback:** Restore from backup
   ```bash
   ssh user@host "mv /opt/fluxor/config.json.backup /opt/fluxor/config.json"
   ```

## Health Checks & Verification

### Post-Deployment Verification

```bash
# Check binary is running
ssh user@host "ps aux | grep get-started"

# Health endpoint
curl http://server:8080/health

# Metrics
curl http://server:8080/metrics

# Server info
curl http://server:8080/info
```

### Common Issues

| Issue | Solution |
|-------|----------|
| Binary not found after push | Check REMOTE_PATH variable in deploy.sh |
| Permission denied | Ensure user has write access to REMOTE_PATH |
| Connection refused | Verify firewall rules and server is reachable |
| Binary crashes on startup | Check config.json format and paths |
| Out of memory | Review maxCCU and workers config settings |

## Rollback Procedures

### Binary Rollback (SSH)
```bash
# Automatic backup is created during deploy.sh
ssh user@host "mv /opt/fluxor/get-started.bak /opt/fluxor/get-started"
ssh user@host "systemctl restart fluxor-get-started"  # If using systemd
```

### Docker Rollback
```bash
# Revert to previous image tag
docker run -d --name fluxor-get-started \
  --replace \
  my-registry/get-started:previous-tag
```

### Kubernetes Rollback
```bash
kubectl rollout history deployment/fluxor-get-started
kubectl rollout undo deployment/fluxor-get-started --to-revision=N
```

## Performance Tuning

### Configuration Recommendations

**High-throughput (50k+ RPS):**
```json
{
  "server": {
    "addr": ":8080",
    "maxCCU": 100000,
    "workers": 500,
    "maxQueue": 50000,
    "readBufferSize": 8192,
    "writeBufferSize": 8192
  }
}
```

**Standard load (10k RPS):**
```json
{
  "server": {
    "addr": ":8080",
    "maxCCU": 10000,
    "workers": 100,
    "maxQueue": 5000
  }
}
```

**Low-latency (< 10ms):**
```json
{
  "server": {
    "addr": ":8080",
    "maxCCU": 5000,
    "workers": 50,
    "maxQueue": 1000,
    "readTimeoutSec": 5,
    "writeTimeoutSec": 5
  }
}
```

## Security Checklist

- [ ] Use TLS in production (`tls.enabled: true`)
- [ ] Obtain certificates from trusted CA (Let's Encrypt, etc.)
- [ ] Run service as non-root user
- [ ] Restrict firewall to necessary ports only
- [ ] Enable monitoring and alerting
- [ ] Regular backup of configuration and state
- [ ] Use secrets management for sensitive config
- [ ] Implement rate limiting
- [ ] Enable audit logging

## Monitoring

### Metrics Endpoint
Server exposes metrics at `/metrics` endpoint for integration with Prometheus, Grafana, etc.

### Key Metrics
- Request count and latency
- Active connections
- Queue depth
- Error rates
- System resource usage (CPU, memory)

Example Prometheus scrape config:
```yaml
scrape_configs:
  - job_name: 'fluxor-get-started'
    static_configs:
      - targets: ['server:8080']
    metrics_path: '/metrics'
    scrape_interval: 10s
```

## Support & Troubleshooting

For deployment issues, check:
1. Server connectivity: `ping server.com`
2. SSH access: `ssh user@server.com "echo OK"`
3. Disk space: `ssh user@server.com "df -h /opt/fluxor"`
4. Service logs: `ssh user@server.com "tail -f /opt/fluxor/app.log"`
5. Binary permissions: `ssh user@server.com "ls -la /opt/fluxor/get-started"`

For runtime issues, see main [README.md](./README.md) and [../../TROUBLESHOOTING.md](../../TROUBLESHOOTING.md).
