# AevovOP Deployment Guide

**Version**: 2.0.0
**Date**: November 20, 2025

---

## Table of Contents

1. [Prerequisites](#prerequisites)
2. [Quick Start](#quick-start)
3. [Docker Deployment](#docker-deployment)
4. [Production Deployment](#production-deployment)
5. [Configuration](#configuration)
6. [Monitoring](#monitoring)
7. [Backup & Recovery](#backup--recovery)
8. [Troubleshooting](#troubleshooting)

---

## Prerequisites

### System Requirements

**Minimum:**
- CPU: 2 cores
- RAM: 4 GB
- Storage: 20 GB SSD
- OS: Linux (Ubuntu 20.04+ recommended)

**Recommended (Production):**
- CPU: 4+ cores
- RAM: 8+ GB
- Storage: 100+ GB SSD
- OS: Linux (Ubuntu 22.04 LTS)

### Software Requirements

- Go 1.21 or higher
- Docker 20.10+ (for containerized deployment)
- Docker Compose 2.0+ (optional)
- PostgreSQL 13+ or SQLite 3.35+ (included with PocketBase)
- Nginx or Caddy (for reverse proxy)

---

## Quick Start

### 1. Build from Source

```bash
# Clone repository
git clone https://github.com/aevov/aevovop.git
cd aevovop

# Install dependencies
go mod download

# Build binary
go build -o aevovop main.go

# Run
./aevovop serve --http=0.0.0.0:8090
```

### 2. Access the System

- **API**: http://localhost:8090/api/aevovop
- **Admin UI**: http://localhost:8090/_/
- **Health Check**: http://localhost:8090/api/health

### 3. Create Admin User

```bash
./aevovop admin create \
  --email admin@example.com \
  --password YourSecurePassword123
```

---

## Docker Deployment

### Using Docker

#### 1. Build Docker Image

```dockerfile
# Dockerfile
FROM golang:1.21-alpine AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o aevovop .

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /app/aevovop .
COPY --from=builder /app/migrations ./migrations

EXPOSE 8090
CMD ["./aevovop", "serve", "--http=0.0.0.0:8090"]
```

#### 2. Build and Run

```bash
# Build image
docker build -t aevovop:2.0.0 .

# Run container
docker run -d \
  --name aevovop \
  -p 8090:8090 \
  -v $(pwd)/pb_data:/root/pb_data \
  -e AEVOVOP_ENV=production \
  aevovop:2.0.0
```

### Using Docker Compose

#### docker-compose.yml

```yaml
version: '3.8'

services:
  aevovop:
    build: .
    container_name: aevovop
    restart: unless-stopped
    ports:
      - "8090:8090"
    volumes:
      - ./pb_data:/root/pb_data
      - ./logs:/root/logs
    environment:
      - AEVOVOP_ENV=production
      - AEVOVOP_LOG_LEVEL=info
      - AEVOVOP_DB_PATH=/root/pb_data/data.db
    networks:
      - aevovop-network
    healthcheck:
      test: ["CMD", "wget", "--quiet", "--tries=1", "--spider", "http://localhost:8090/api/health"]
      interval: 30s
      timeout: 10s
      retries: 3

  nginx:
    image: nginx:alpine
    container_name: aevovop-nginx
    restart: unless-stopped
    ports:
      - "80:80"
      - "443:443"
    volumes:
      - ./nginx.conf:/etc/nginx/nginx.conf:ro
      - ./ssl:/etc/nginx/ssl:ro
    depends_on:
      - aevovop
    networks:
      - aevovop-network

networks:
  aevovop-network:
    driver: bridge
```

#### Start Services

```bash
# Start all services
docker-compose up -d

# View logs
docker-compose logs -f aevovop

# Stop services
docker-compose down
```

---

## Production Deployment

### 1. System Service (systemd)

Create `/etc/systemd/system/aevovop.service`:

```ini
[Unit]
Description=AevovOP Service
After=network.target

[Service]
Type=simple
User=aevovop
Group=aevovop
WorkingDirectory=/opt/aevovop
ExecStart=/opt/aevovop/aevovop serve --http=0.0.0.0:8090
Restart=on-failure
RestartSec=5s

# Environment variables
Environment="AEVOVOP_ENV=production"
Environment="AEVOVOP_LOG_LEVEL=info"

# Security
NoNewPrivileges=true
PrivateTmp=true
ProtectSystem=strict
ProtectHome=true
ReadWritePaths=/opt/aevovop/pb_data /opt/aevovop/logs

# Resource limits
LimitNOFILE=65536
MemoryLimit=2G

[Install]
WantedBy=multi-user.target
```

#### Enable and Start Service

```bash
# Create user
sudo useradd -r -s /bin/false aevovop

# Create directories
sudo mkdir -p /opt/aevovop/{pb_data,logs}
sudo chown -R aevovop:aevovop /opt/aevovop

# Copy binary
sudo cp aevovop /opt/aevovop/
sudo chown aevovop:aevovop /opt/aevovop/aevovop

# Enable and start
sudo systemctl daemon-reload
sudo systemctl enable aevovop
sudo systemctl start aevovop

# Check status
sudo systemctl status aevovop

# View logs
sudo journalctl -u aevovop -f
```

### 2. Reverse Proxy (Nginx)

Create `/etc/nginx/sites-available/aevovop`:

```nginx
upstream aevovop_backend {
    server 127.0.0.1:8090;
    keepalive 64;
}

# HTTP redirect to HTTPS
server {
    listen 80;
    listen [::]:80;
    server_name api.aevovop.com;

    location /.well-known/acme-challenge/ {
        root /var/www/certbot;
    }

    location / {
        return 301 https://$server_name$request_uri;
    }
}

# HTTPS server
server {
    listen 443 ssl http2;
    listen [::]:443 ssl http2;
    server_name api.aevovop.com;

    # SSL certificates
    ssl_certificate /etc/letsencrypt/live/api.aevovop.com/fullchain.pem;
    ssl_certificate_key /etc/letsencrypt/live/api.aevovop.com/privkey.pem;

    # SSL configuration
    ssl_protocols TLSv1.2 TLSv1.3;
    ssl_prefer_server_ciphers on;
    ssl_ciphers ECDHE-RSA-AES256-GCM-SHA512:DHE-RSA-AES256-GCM-SHA512:ECDHE-RSA-AES256-GCM-SHA384:DHE-RSA-AES256-GCM-SHA384;
    ssl_session_cache shared:SSL:10m;
    ssl_session_timeout 10m;

    # Security headers
    add_header X-Frame-Options "SAMEORIGIN" always;
    add_header X-Content-Type-Options "nosniff" always;
    add_header X-XSS-Protection "1; mode=block" always;
    add_header Strict-Transport-Security "max-age=31536000; includeSubDomains" always;

    # Logging
    access_log /var/log/nginx/aevovop-access.log;
    error_log /var/log/nginx/aevovop-error.log;

    # Proxy settings
    location / {
        proxy_pass http://aevovop_backend;
        proxy_http_version 1.1;

        # Headers
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
        proxy_set_header Connection "";

        # Timeouts
        proxy_connect_timeout 60s;
        proxy_send_timeout 60s;
        proxy_read_timeout 60s;

        # Buffer settings
        proxy_buffering on;
        proxy_buffer_size 4k;
        proxy_buffers 8 4k;
    }

    # WebSocket support (for streaming)
    location /api/aevovop/inference/stream {
        proxy_pass http://aevovop_backend;
        proxy_http_version 1.1;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection "upgrade";
        proxy_set_header Host $host;
        proxy_cache_bypass $http_upgrade;
    }

    # File upload size
    client_max_body_size 100M;

    # Gzip compression
    gzip on;
    gzip_vary on;
    gzip_proxied any;
    gzip_comp_level 6;
    gzip_types text/plain text/css text/xml text/javascript application/json application/javascript application/xml+rss;
}
```

#### Enable Site

```bash
# Enable site
sudo ln -s /etc/nginx/sites-available/aevovop /etc/nginx/sites-enabled/

# Test configuration
sudo nginx -t

# Reload Nginx
sudo systemctl reload nginx
```

### 3. SSL Certificate (Let's Encrypt)

```bash
# Install Certbot
sudo apt-get update
sudo apt-get install certbot python3-certbot-nginx

# Obtain certificate
sudo certbot --nginx -d api.aevovop.com

# Auto-renewal (already set up by certbot)
sudo certbot renew --dry-run
```

### 4. Firewall Configuration

```bash
# UFW firewall
sudo ufw allow 22/tcp    # SSH
sudo ufw allow 80/tcp    # HTTP
sudo ufw allow 443/tcp   # HTTPS
sudo ufw enable

# Check status
sudo ufw status
```

---

## Configuration

### Environment Variables

Create `.env` file:

```bash
# Application
AEVOVOP_ENV=production
AEVOVOP_LOG_LEVEL=info
AEVOVOP_PORT=8090

# Database
AEVOVOP_DB_PATH=./pb_data/data.db

# Storage Providers
AWS_ACCESS_KEY_ID=your_access_key
AWS_SECRET_ACCESS_KEY=your_secret_key
AWS_REGION=us-east-1
AWS_S3_BUCKET=aevovop-storage

IPFS_API_URL=http://localhost:5001

# Security
AEVOVOP_SECRET_KEY=your_secret_key_min_32_chars
AEVOVOP_JWT_SECRET=your_jwt_secret_min_32_chars

# Rewards
AEVOVOP_REWARD_MIN_STAKE=100
AEVOVOP_REWARD_BASE_VALIDATION=10
AEVOVOP_REWARD_BASE_STORAGE=2

# Consensus
AEVOVOP_CONSENSUS_MIN_VALIDATORS=3
AEVOVOP_CONSENSUS_THRESHOLD=0.66
AEVOVOP_CONSENSUS_TIMEOUT=300

# Analytics
AEVOVOP_ANALYTICS_ENABLED=true
AEVOVOP_ANALYTICS_RETENTION_DAYS=30
```

### Configuration File

Create `config.json`:

```json
{
  "app": {
    "name": "AevovOP",
    "version": "2.0.0",
    "env": "production"
  },
  "server": {
    "host": "0.0.0.0",
    "port": 8090,
    "read_timeout": 60,
    "write_timeout": 60
  },
  "database": {
    "path": "./pb_data/data.db",
    "max_connections": 100
  },
  "storage": {
    "providers": ["s3", "ipfs"],
    "min_redundancy": 3,
    "encryption": true,
    "compression": "gzip"
  },
  "consensus": {
    "min_validators": 3,
    "max_validators": 21,
    "threshold": 0.66,
    "timeout": 300
  },
  "rewards": {
    "base_amounts": {
      "validation": 10.0,
      "pattern_submission": 5.0,
      "storage_provision": 2.0
    },
    "minimum_stake": 100.0,
    "minimum_reputation": 30.0
  },
  "analytics": {
    "enabled": true,
    "collection_interval": 60,
    "retention_days": 30
  }
}
```

---

## Monitoring

### Health Checks

```bash
# Application health
curl http://localhost:8090/api/health

# Storage health
curl http://localhost:8090/api/aevovop/storage/health

# Network health
curl http://localhost:8090/api/aevovop/network/health

# Analytics health
curl http://localhost:8090/api/aevovop/analytics/health
```

### Metrics Collection

#### Prometheus Integration

Create `prometheus.yml`:

```yaml
global:
  scrape_interval: 15s
  evaluation_interval: 15s

scrape_configs:
  - job_name: 'aevovop'
    static_configs:
      - targets: ['localhost:8090']
    metrics_path: '/api/aevovop/analytics/metrics'
    params:
      category: ['system']
```

#### Grafana Dashboard

Import dashboard JSON from `monitoring/grafana-dashboard.json`

Key metrics to monitor:
- Request throughput and latency
- Consensus success rate
- Node count and health
- Storage utilization
- Reward distribution
- Error rates

### Logging

Configure centralized logging:

```bash
# Rsyslog configuration
echo "*.* @@log-server:514" | sudo tee -a /etc/rsyslog.conf
sudo systemctl restart rsyslog
```

View logs:
```bash
# Application logs
sudo journalctl -u aevovop -f

# Nginx access logs
sudo tail -f /var/log/nginx/aevovop-access.log

# Nginx error logs
sudo tail -f /var/log/nginx/aevovop-error.log
```

---

## Backup & Recovery

### Database Backup

```bash
#!/bin/bash
# backup.sh

BACKUP_DIR="/backups/aevovop"
DATE=$(date +%Y%m%d_%H%M%S)
DB_PATH="/opt/aevovop/pb_data/data.db"

# Create backup directory
mkdir -p $BACKUP_DIR

# Backup database
cp $DB_PATH "$BACKUP_DIR/data_$DATE.db"

# Compress backup
gzip "$BACKUP_DIR/data_$DATE.db"

# Keep only last 30 days
find $BACKUP_DIR -name "data_*.db.gz" -mtime +30 -delete

echo "Backup completed: data_$DATE.db.gz"
```

Schedule with cron:
```bash
# Daily backup at 2 AM
0 2 * * * /opt/aevovop/backup.sh
```

### Restore from Backup

```bash
# Stop service
sudo systemctl stop aevovop

# Restore database
gunzip -c /backups/aevovop/data_20251120_020000.db.gz > /opt/aevovop/pb_data/data.db

# Start service
sudo systemctl start aevovop
```

---

## Troubleshooting

### Common Issues

#### 1. Service Won't Start

**Check logs:**
```bash
sudo journalctl -u aevovop -n 50
```

**Common causes:**
- Port already in use
- Permission issues
- Missing configuration
- Database corruption

**Solutions:**
```bash
# Check port usage
sudo lsof -i :8090

# Fix permissions
sudo chown -R aevovop:aevovop /opt/aevovop

# Reset database (caution!)
rm /opt/aevovop/pb_data/data.db
```

#### 2. High Memory Usage

**Monitor memory:**
```bash
ps aux | grep aevovop
```

**Solutions:**
- Increase system memory
- Adjust resource limits in systemd
- Enable swap
- Optimize queries

#### 3. Slow Response Times

**Check:**
- Database size
- Index optimization
- Network latency
- Resource utilization

**Solutions:**
```bash
# Vacuum database
sqlite3 /opt/aevovop/pb_data/data.db "VACUUM;"

# Analyze and optimize
sqlite3 /opt/aevovop/pb_data/data.db "ANALYZE;"
```

#### 4. Consensus Failures

**Check:**
- Node connectivity
- Network health
- Validator availability
- Timeout settings

**Solutions:**
- Increase timeout values
- Add more validators
- Check network configuration

#### 5. Storage Provider Failures

**Check:**
- Provider health status
- Credentials and permissions
- Network connectivity
- Quotas and limits

**Solutions:**
```bash
# Test S3 connectivity
aws s3 ls s3://your-bucket --region us-east-1

# Test IPFS connectivity
curl http://localhost:5001/api/v0/id
```

### Debug Mode

Enable debug logging:

```bash
# Set log level
export AEVOVOP_LOG_LEVEL=debug

# Restart service
sudo systemctl restart aevovop

# View debug logs
sudo journalctl -u aevovop -f
```

### Performance Tuning

#### Database Optimization

```sql
-- Enable WAL mode
PRAGMA journal_mode=WAL;

-- Set cache size (in KB)
PRAGMA cache_size=-64000;

-- Enable memory-mapped I/O
PRAGMA mmap_size=268435456;

-- Optimize on startup
PRAGMA optimize;
```

#### System Tuning

```bash
# Increase file descriptors
echo "* soft nofile 65536" | sudo tee -a /etc/security/limits.conf
echo "* hard nofile 65536" | sudo tee -a /etc/security/limits.conf

# Increase max connections
echo "net.core.somaxconn = 1024" | sudo tee -a /etc/sysctl.conf
sudo sysctl -p
```

---

## Scaling

### Horizontal Scaling

For high-traffic deployments:

1. **Load Balancer** (HAProxy/Nginx)
2. **Multiple AevovOP Instances**
3. **Shared Database** (PostgreSQL)
4. **Redis Cache** (Optional)

### Kubernetes Deployment

See `k8s/` directory for Kubernetes manifests.

---

## Security Checklist

- [ ] Use HTTPS with valid SSL certificates
- [ ] Enable firewall (UFW/iptables)
- [ ] Use strong passwords and secrets
- [ ] Keep system and dependencies updated
- [ ] Enable rate limiting
- [ ] Implement proper authentication
- [ ] Regular security audits
- [ ] Monitor for suspicious activity
- [ ] Backup encryption keys
- [ ] Document incident response plan

---

## Support

- **Documentation**: https://docs.aevovop.com
- **Issues**: https://github.com/aevov/aevovop/issues
- **Community**: https://discord.gg/aevovop
- **Email**: support@aevovop.com

---

**Deployment checklist completed! Your AevovOP system is production-ready.** 🚀
