# Deployment Guide - Crypto Payment Gateway

## 🚀 Quick Deploy with Docker

The easiest way to deploy the crypto payment gateway.

### Prerequisites
- Docker 20.10+
- Docker Compose 2.0+
- 2GB RAM minimum
- 10GB disk space

### Step 1: Clone and Configure

```bash
cd /root/crypto-payment-gateway
cp .env.example .env
nano .env
```

### Step 2: Update Environment Variables

**Required Settings:**
```env
# Database
DB_PASSWORD=your_secure_password_here

# Security (MUST be exactly 32 characters)
ENCRYPTION_KEY=your-32-character-encryption-key!

# Blockchain RPCs (Get your own API keys)
ETHEREUM_RPC_URL=https://mainnet.infura.io/v3/YOUR_INFURA_KEY
BSC_RPC_URL=https://bsc-dataseed.binance.org
```

### Step 3: Start Services

```bash
docker-compose up -d
```

### Step 4: Verify Deployment

```bash
# Check services
docker-compose ps

# Check logs
docker-compose logs -f api

# Test API
curl http://localhost:8080/health
```

## 🔧 Manual Deployment

### Prerequisites
- Go 1.18+
- PostgreSQL 15+
- Linux/macOS/Windows

### Step 1: Install Dependencies

```bash
# Install Go
wget https://go.dev/dl/go1.20.linux-amd64.tar.gz
sudo tar -C /usr/local -xzf go1.20.linux-amd64.tar.gz
export PATH=$PATH:/usr/local/go/bin

# Install PostgreSQL
sudo apt update
sudo apt install postgresql postgresql-contrib
```

### Step 2: Setup Database

```bash
# Create database
sudo -u postgres psql
CREATE DATABASE crypto_gateway;
CREATE USER crypto_user WITH PASSWORD 'your_password';
GRANT ALL PRIVILEGES ON DATABASE crypto_gateway TO crypto_user;
\q

# Run migrations
psql -U crypto_user -d crypto_gateway -f migrations/001_create_tables.up.sql
```

### Step 3: Build Application

```bash
cd /root/crypto-payment-gateway
go mod download
go build -o bin/api cmd/api/main.go
```

### Step 4: Run Application

```bash
# Set environment variables
export DB_PASSWORD=your_password
export ENCRYPTION_KEY=your-32-character-key-here!!!!!

# Run
./bin/api
```

## 🌐 Production Deployment

### Using Systemd (Linux)

Create service file:
```bash
sudo nano /etc/systemd/system/crypto-gateway.service
```

```ini
[Unit]
Description=Crypto Payment Gateway API
After=network.target postgresql.service

[Service]
Type=simple
User=www-data
WorkingDirectory=/opt/crypto-payment-gateway
ExecStart=/opt/crypto-payment-gateway/bin/api
Restart=always
RestartSec=10
EnvironmentFile=/opt/crypto-payment-gateway/.env

[Install]
WantedBy=multi-user.target
```

Enable and start:
```bash
sudo systemctl daemon-reload
sudo systemctl enable crypto-gateway
sudo systemctl start crypto-gateway
sudo systemctl status crypto-gateway
```

### Using Nginx Reverse Proxy

```nginx
server {
    listen 80;
    server_name api.yourdomain.com;

    location / {
        proxy_pass http://localhost:8080;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }
}
```

### SSL with Let's Encrypt

```bash
sudo apt install certbot python3-certbot-nginx
sudo certbot --nginx -d api.yourdomain.com
```

## ☁️ Cloud Deployment

### AWS EC2

1. **Launch EC2 Instance**
   - AMI: Ubuntu 22.04 LTS
   - Instance Type: t3.medium (2 vCPU, 4GB RAM)
   - Storage: 20GB SSD

2. **Security Group**
   ```
   Inbound Rules:
   - SSH (22) from your IP
   - HTTP (80) from anywhere
   - HTTPS (443) from anywhere
   - PostgreSQL (5432) from VPC only
   ```

3. **Deploy**
   ```bash
   ssh ubuntu@your-ec2-ip
   git clone your-repo
   cd crypto-payment-gateway
   docker-compose up -d
   ```

### DigitalOcean Droplet

1. **Create Droplet**
   - Image: Docker on Ubuntu 22.04
   - Size: 2GB RAM / 1 vCPU
   - Region: Choose closest to users

2. **Deploy**
   ```bash
   ssh root@your-droplet-ip
   git clone your-repo
   cd crypto-payment-gateway
   docker-compose up -d
   ```

### Google Cloud Run

```bash
# Build container
gcloud builds submit --tag gcr.io/PROJECT_ID/crypto-gateway

# Deploy
gcloud run deploy crypto-gateway \
  --image gcr.io/PROJECT_ID/crypto-gateway \
  --platform managed \
  --region us-central1 \
  --allow-unauthenticated
```

## 🔐 Security Checklist

- [ ] Change default passwords
- [ ] Use strong encryption key (32 characters)
- [ ] Enable HTTPS/SSL
- [ ] Configure firewall
- [ ] Set up rate limiting
- [ ] Enable database backups
- [ ] Use environment variables for secrets
- [ ] Implement monitoring
- [ ] Set up log rotation
- [ ] Regular security updates

## 📊 Monitoring

### Logs

```bash
# Docker logs
docker-compose logs -f api

# System logs
journalctl -u crypto-gateway -f

# Application logs
tail -f /var/log/crypto-gateway/app.log
```

### Health Checks

```bash
# API health
curl http://localhost:8080/health

# Database health
docker exec crypto_gateway_db pg_isready

# Disk space
df -h

# Memory usage
free -m
```

### Metrics (Optional)

Add Prometheus monitoring:
```yaml
# docker-compose.yml
prometheus:
  image: prom/prometheus
  volumes:
    - ./prometheus.yml:/etc/prometheus/prometheus.yml
  ports:
    - "9090:9090"

grafana:
  image: grafana/grafana
  ports:
    - "3000:3000"
```

## 🔄 Backup & Recovery

### Database Backup

```bash
# Backup
docker exec crypto_gateway_db pg_dump -U postgres crypto_gateway > backup.sql

# Restore
docker exec -i crypto_gateway_db psql -U postgres crypto_gateway < backup.sql
```

### Automated Backups

```bash
# Add to crontab
0 2 * * * /opt/crypto-gateway/scripts/backup.sh
```

```bash
#!/bin/bash
# backup.sh
DATE=$(date +%Y%m%d_%H%M%S)
docker exec crypto_gateway_db pg_dump -U postgres crypto_gateway > /backups/db_$DATE.sql
find /backups -name "db_*.sql" -mtime +7 -delete
```

## 🚨 Troubleshooting

### API Won't Start

```bash
# Check logs
docker-compose logs api

# Check database connection
docker exec crypto_gateway_db psql -U postgres -c "SELECT 1"

# Verify environment variables
docker exec crypto_gateway_api env | grep DB_
```

### Database Connection Issues

```bash
# Check PostgreSQL is running
docker ps | grep postgres

# Check connection
docker exec crypto_gateway_db psql -U postgres -c "\l"

# Reset database
docker-compose down -v
docker-compose up -d
```

### High Memory Usage

```bash
# Check memory
docker stats

# Restart services
docker-compose restart

# Increase limits in docker-compose.yml
services:
  api:
    mem_limit: 1g
```

## 📈 Scaling

### Horizontal Scaling

```yaml
# docker-compose.yml
services:
  api:
    deploy:
      replicas: 3
    
  nginx:
    image: nginx
    volumes:
      - ./nginx.conf:/etc/nginx/nginx.conf
```

### Load Balancer

```nginx
upstream api_backend {
    server api1:8080;
    server api2:8080;
    server api3:8080;
}

server {
    location / {
        proxy_pass http://api_backend;
    }
}
```

## 🎯 Performance Tuning

### PostgreSQL

```sql
-- Increase connections
ALTER SYSTEM SET max_connections = 200;

-- Increase shared buffers
ALTER SYSTEM SET shared_buffers = '256MB';

-- Reload configuration
SELECT pg_reload_conf();
```

### Application

```env
# Increase worker processes
GOMAXPROCS=4

# Database pool
DB_MAX_CONNECTIONS=25
DB_MAX_IDLE=5
```

## 📞 Support

- Documentation: README.md
- Issues: GitHub Issues
- Email: support@example.com
