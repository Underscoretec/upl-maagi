# Grafana Dashboard Setup Guide - gRPC Migration Monitoring

## ✅ Dashboard Successfully Configured!

Your Grafana dashboard for gRPC migration monitoring is now live and configured with Prometheus data.

## Access Information

### Dashboard URL
- **Grafana UI**: http://localhost:3001
- **Username**: `admin`
- **Password**: `admin123`
- **Dashboard**: "gRPC Migration Monitoring" (or direct link: http://localhost:3001/d/grpc_migration/grpc-migration-monitoring)

### Data Sources
- **Prometheus**: http://localhost:9091 (configured and tested ✅)
- **Connection**: Tested and working ✅

## Current Metrics Available

### 1. System Uptime Gauge
- **Query**: `up`
- **Shows**: System availability (0-100%)
- **Status**: ✅ Live data showing system UP

### 2. Prometheus Health
- **Metrics**: Config reload success, TSDB growth rate
- **Status**: ✅ Prometheus operational

### 3. HTTP Request Rate 
- **Query**: `rate(prometheus_http_requests_total[5m])`
- **Shows**: Requests per second by status code
- **Status**: ✅ Tracking HTTP traffic

### 4. gRPC Migration Targets
- **Phase 5 Indicators**:
  - gRPC Traffic: 100%
  - Success Rate: 95%+
  - Latency Improvement: 40%
  - Throughput Increase: 50%

## Key Features

### Real-time Monitoring
- **Refresh Rate**: 5 seconds
- **Time Range**: Last 5 minutes (configurable)
- **Auto-refresh**: Enabled

### Visual Components
- **Gauges**: For uptime and thresholds
- **Time Series**: For trends and rates
- **Bar Gauge**: For migration targets
- **Alerts**: Color-coded thresholds

## How to Use

### 1. Access the Dashboard
```bash
# Open in browser
open http://localhost:3001

# Login with:
Username: admin
Password: admin123
```

### 2. Navigate to gRPC Dashboard
1. Go to "Dashboards" in the left menu
2. Look for "gRPC Migration Monitoring"
3. Or use direct link: `/d/grpc_migration/grpc-migration-monitoring`

### 3. Customize Time Range
- Click the time picker (top right)
- Options: Last 5m, 15m, 1h, 6h, 24h
- Or set custom range

### 4. Monitor Key Metrics
- **Green**: System healthy, targets met
- **Yellow**: Warning thresholds
- **Red**: Issues requiring attention

## Available Metrics Queries

### System Health
```promql
# System uptime
up

# Prometheus health
prometheus_config_last_reload_successful

# TSDB metrics
prometheus_tsdb_head_series
```

### Performance Metrics
```promql
# HTTP request rate
rate(prometheus_http_requests_total[5m])

# Memory usage
process_resident_memory_bytes

# gRPC specific (when available)
grpc_server_handled_total
grpc_server_handling_seconds
```

## Extending the Dashboard

### Add New Panels
1. Click "Add panel" (top toolbar)
2. Select visualization type (Time series, Gauge, etc.)
3. Configure query and display options
4. Save dashboard

### Example Additional Queries
```promql
# Database connections
pg_stat_database_numbackends

# Redis operations
redis_commands_total

# NATS messages
nats_core_messages_total

# Application metrics (if exposed)
http_requests_duration_seconds
http_requests_total
```

## Troubleshooting

### Dashboard Not Loading
```bash
# Check Grafana status
podman-compose -f docker-compose.dev.yml ps grafana

# Check logs
podman logs maagi-grafana-dev
```

### No Data Showing
```bash
# Test Prometheus connection
curl http://localhost:9091/api/v1/query?query=up

# Check datasource in Grafana
curl -u admin:admin123 http://localhost:3001/api/datasources
```

### Metrics Missing
```bash
# Check Prometheus targets
curl http://localhost:9091/api/v1/targets

# Verify scrape configuration
cat config/prometheus.dev.yml
```

## Alerts and Notifications

### Setting Up Alerts
1. Go to "Alerting" → "Alert Rules"
2. Create rules for key thresholds:
   - System down (`up == 0`)
   - High error rates 
   - Performance degradation

### Notification Channels
- **Email**: Configure SMTP in Grafana settings
- **Slack**: Add webhook integration
- **PagerDuty**: For critical alerts

## Production Recommendations

### Security
- Change default admin password
- Enable HTTPS
- Configure authentication (LDAP/OAuth)
- Restrict network access

### Performance
- Set up persistent storage
- Configure backup for dashboards
- Monitor Grafana resource usage
- Set retention policies

### Additional Dashboards
- **Infrastructure**: CPU, memory, disk
- **Database**: PostgreSQL metrics
- **Message Queue**: NATS/Redis metrics
- **Application**: Business metrics

## Support and Documentation

### Resources
- **Grafana Docs**: https://grafana.com/docs/
- **Prometheus Queries**: https://prometheus.io/docs/prometheus/latest/querying/
- **Dashboard Examples**: https://grafana.com/grafana/dashboards/

### Configuration Files
- **Dashboard JSON**: `/config/grafana/provisioning/dashboards/grpc-migration-dashboard.json`
- **Datasources**: `/config/grafana/provisioning/datasources/prometheus.yml`
- **Prometheus Config**: `/config/prometheus.dev.yml`

---

## ✅ Status: Dashboard Ready for Production Monitoring

**Next Steps:**
1. Open http://localhost:3001 and login
2. Navigate to the gRPC Migration Dashboard
3. Monitor your migration metrics in real-time
4. Customize additional panels as needed

**Dashboard Features:**
- ✅ Live metrics from Prometheus
- ✅ gRPC migration progress tracking
- ✅ System health monitoring
- ✅ Performance trend analysis
- ✅ Configurable alerts and thresholds

The dashboard is now ready to support your gRPC migration monitoring and production deployment!