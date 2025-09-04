# Grafana Dashboard Setup

## 🚀 Quick Start

### 1. Start Grafana
```bash
# Start Grafana
docker-compose up -d grafana

# Or all services
docker-compose up -d
```

### 2. Access Grafana
- **URL**: http://localhost:3001
- **Login**: admin
- **Password**: admin

### 3. Configure Prometheus as Data Source

1. Open Grafana (http://localhost:3001)
2. Go to **Configuration** → **Data Sources**
3. Click **Add data source**
4. Select **Prometheus**
5. In **URL** field enter: `http://prometheus:9090`
6. Click **Save & Test**

### 4. Import Dashboard

#### Method 1: Automatic (if provisioning works)
Dashboards should load automatically.

#### Method 2: Manual Import
1. Go to **Dashboards** → **Import**
2. Click **Upload JSON file**
3. Select file `monitoring/grafana/dashboards/go-stats-dashboard.json`
4. Click **Load**

#### Method 3: Copy JSON
1. Open file `monitoring/grafana/dashboards/go-stats-dashboard.json`
2. Copy the content
3. In Grafana go to **Dashboards** → **Import**
4. Paste JSON in the field
5. Click **Load**

## 🔧 Troubleshooting

### Problem: Dashboards not loading automatically
**Solution**: Import manually (see Method 2 above)

### Problem: No data in dashboard
**Solution**: 
1. Check that Prometheus is running: http://localhost:9090
2. Check that application sends metrics: http://localhost:3005/metrics
3. Check Prometheus connection in Grafana

### Problem: "Failed to load home dashboard"
**Solution**: 
1. Go to **Dashboards** → **Browse**
2. Select any dashboard
3. Or create a new dashboard

## 📊 Available Dashboards

- **Go Stats Daemon Dashboard** - main dashboard with application metrics
- **Simple Dashboard** - simplified dashboard for testing

## 🎯 Useful Metrics

### Prometheus queries:
```promql
# Service status
up{job="go-stats-daemon"}

# HTTP requests
rate(prometheus_http_requests_total[5m])

# Memory usage
go_memstats_heap_inuse_bytes

# Number of goroutines
go_goroutines
```

### Test metrics:
```bash
# Send test metrics
echo "test.counter:1|c" | nc localhost 3000
echo "test.gauge:42.5|g" | nc localhost 3000
echo "test.timer:100|ms" | nc localhost 3000

# Check metrics
curl http://localhost:3005/metrics
```
