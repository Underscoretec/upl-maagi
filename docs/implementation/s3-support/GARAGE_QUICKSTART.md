# Garage S3 Quick Start Guide

## Overview

Garage is now configured and running as part of the MAAGI development environment. This document provides quick reference for using the Garage S3-compatible storage.

## Service Status

**Container:** `maagi-garage-dev`
**Image:** `docker.io/dxflrs/garage:v2.1.0`
**Configuration:** `docker/garage/garage.toml`
**Status:** ✅ Running and Healthy

> **Note:** Garage v2.1.0 introduces breaking configuration changes:
> - `replication_mode` is replaced with `replication_factor`
> - Health endpoint behavior changed (returns 503 until cluster is configured)
> - Enhanced output formatting for bucket and key info

### Endpoints

- **S3 API:** http://localhost:3902
- **Admin API:** http://localhost:3900
- **Web UI:** http://localhost:3903
- **K2V API:** http://localhost:3904 (optional key-value storage)

### Cluster Configuration

- **Node ID:** `7bba199d3fd7f989`
- **Zone:** `dc1`
- **Capacity:** 5 GB
- **Replication Factor:** 1 (single copy, development only)
- **Database Engine:** LMDB
- **Compression Level:** 1

## Access Credentials

Add these to your `.env.local` file:

```bash
# Garage S3 Configuration (v2.1.0)
S3_ENDPOINT=http://localhost:3902
S3_REGION=garage
S3_ACCESS_KEY_ID=GK92f9df95c81d9e68a5eec0cf
S3_SECRET_ACCESS_KEY=2bba9a13414ba4af7a0215d3d9790cf1667d065be89d27f804c0cafdb91cdb4c
S3_USE_SSL=false
S3_FORCE_PATH_STYLE=true
S3_BUCKET_DOCUMENTS=maagi-documents
S3_BUCKET_PROPERTIES=maagi-properties
S3_BUCKET_TEMPLATES=maagi-templates
S3_DEFAULT_BUCKET=maagi-storage
```

## Available Buckets

1. **maagi-storage** - Default bucket for general file storage
2. **maagi-documents** - Document module storage
3. **maagi-properties** - Property-related files (images, documents)
4. **maagi-templates** - Template files (HTML, CSS)

## Usage Examples

### Using AWS CLI

List all buckets:
```bash
AWS_ACCESS_KEY_ID=GK92f9df95c81d9e68a5eec0cf \
AWS_SECRET_ACCESS_KEY=2bba9a13414ba4af7a0215d3d9790cf1667d065be89d27f804c0cafdb91cdb4c \
aws --endpoint-url http://localhost:3902 --region garage s3 ls
```

List files in a bucket:
```bash
aws --endpoint-url http://localhost:3902 --region garage \
  s3 ls s3://maagi-storage/
```

Upload a file:
```bash
aws --endpoint-url http://localhost:3902 --region garage \
  s3 cp /path/to/file.pdf s3://maagi-documents/file.pdf
```

Download a file:
```bash
aws --endpoint-url http://localhost:3902 --region garage \
  s3 cp s3://maagi-documents/file.pdf /path/to/destination.pdf
```

Delete a file:
```bash
aws --endpoint-url http://localhost:3902 --region garage \
  s3 rm s3://maagi-storage/file.txt
```

### Using Go AWS SDK (Already Implemented)

The existing `S3Storage` implementation at `internal/modules/files/infrastructure/storage/s3_storage.go` already supports S3-compatible services like Garage.

Example configuration:
```go
cfg := &config.S3Config{
    Endpoint:        "http://localhost:3902",
    Region:          "garage",
    AccessKeyID:     "GK92f9df95c81d9e68a5eec0cf",
    SecretAccessKey: "2bba9a13414ba4af7a0215d3d9790cf1667d065be89d27f804c0cafdb91cdb4c",
    UseSSL:          false,
    ForcePathStyle:  true,
}

storage, err := storage.NewS3Storage(cfg, logger)
```

## Management Commands

### Start/Stop Garage

Start Garage:
```bash
podman-compose -f docker-compose.dev.yml up -d garage
```

Stop Garage:
```bash
podman-compose -f docker-compose.dev.yml stop garage
```

Restart Garage:
```bash
podman-compose -f docker-compose.dev.yml restart garage
```

### Check Status

Container status:
```bash
podman ps | grep garage
```

Cluster status:
```bash
podman exec maagi-garage-dev /garage status
```

View logs:
```bash
podman logs maagi-garage-dev
```

Follow logs:
```bash
podman logs -f maagi-garage-dev
```

### Bucket Management

Create a new bucket:
```bash
podman exec maagi-garage-dev /garage bucket create my-new-bucket
```

Grant access to a bucket:
```bash
podman exec maagi-garage-dev /garage bucket allow \
  --read --write my-new-bucket --key garage_dev_key
```

List all buckets:
```bash
podman exec maagi-garage-dev /garage bucket list
```

Get bucket info:
```bash
podman exec maagi-garage-dev /garage bucket info maagi-storage
```

### Access Key Management

Create a new access key:
```bash
podman exec maagi-garage-dev /garage key create my-new-key
```

List access keys:
```bash
podman exec maagi-garage-dev /garage key list
```

Get key information:
```bash
podman exec maagi-garage-dev /garage key info garage_dev_key
```

Delete an access key:
```bash
podman exec maagi-garage-dev /garage key delete my-key
```

### Layout Management

View current layout:
```bash
podman exec maagi-garage-dev /garage layout show
```

## Reinitialization

If you need to completely reset and reinitialize Garage:

1. Stop and remove the container:
```bash
podman-compose -f docker-compose.dev.yml down
podman volume rm maagi_garage_data_dev maagi_garage_meta_dev
```

2. Start the container:
```bash
podman-compose -f docker-compose.dev.yml up -d garage
```

3. Run initialization script:
```bash
./docker/scripts/init-garage.sh
```

## Monitoring

### Health Check

HTTP health endpoint:
```bash
curl -f http://localhost:3900/health
```

### Metrics

Prometheus metrics endpoint:
```bash
curl http://localhost:3900/metrics
```

The Garage metrics are automatically scraped by Prometheus at `localhost:9091`.

### Grafana Dashboard

Access Grafana at http://localhost:3001 (admin/admin123) to view Garage metrics.

## Troubleshooting

### Container Won't Start

Check logs:
```bash
podman logs maagi-garage-dev
```

Common issues:
- Invalid RPC secret format (must be 64 hex characters)
- Port conflicts (ensure 3900-3903 are available)
- Volume permission issues

### Cannot Connect to S3 API

1. Verify container is running:
```bash
podman ps | grep garage
```

2. Check health endpoint:
```bash
curl http://localhost:3900/health
```

3. Verify ports are exposed:
```bash
podman port maagi-garage-dev
```

### Access Denied Errors

1. Verify credentials are correct
2. Check bucket permissions:
```bash
podman exec maagi-garage-dev /garage bucket info <bucket-name>
```

3. Grant permissions if needed:
```bash
podman exec maagi-garage-dev /garage bucket allow \
  --read --write <bucket-name> --key garage_dev_key
```

### Storage Full

Check available space:
```bash
podman exec maagi-garage-dev /garage status
```

Increase capacity (requires layout changes):
```bash
podman exec maagi-garage-dev /garage layout assign -z dc1 -c 10G <node-id>
podman exec maagi-garage-dev /garage layout apply --version <next-version>
```

## Security Notes

⚠️ **Development Only**

The current configuration is for **development use only**:

- Single-node setup with no replication
- No TLS/SSL encryption
- Default admin token
- Exposed ports on localhost
- 5GB storage capacity limit

### Production Recommendations

For production deployment:

1. **Use Multi-Node Cluster:** Deploy at least 3 nodes for redundancy
2. **Enable Replication:** Set `replication_mode = "3"` for 3x replication
3. **Secure Admin API:** Use strong admin token and restrict access
4. **Enable TLS:** Use reverse proxy (nginx) with TLS certificates
5. **Increase Capacity:** Assign appropriate storage capacity per node
6. **Network Security:** Use firewall rules to restrict access
7. **Backup Strategy:** Implement regular backups of Garage data
8. **Monitor Metrics:** Set up alerting for storage, performance, errors

## Next Steps

1. ✅ Garage is running and initialized
2. ✅ Buckets are created
3. ✅ Access credentials are configured
4. ⏳ Update application configuration to use Garage
5. ⏳ Implement S3 integration in modules
6. ⏳ Add tests for S3 operations
7. ⏳ Update documentation with S3 usage examples

## References

- [Garage Documentation](https://garagehq.deuxfleurs.fr/documentation/)
- [Garage GitHub](https://github.com/deuxfleurs-org/garage)
- [S3 API Compatibility](https://garagehq.deuxfleurs.fr/documentation/reference-manual/s3-compatibility/)
- [Implementation Plan](./01-IMPLEMENTATION-PLAN.md)

## Support

For issues or questions:
- Check the [Garage documentation](https://garagehq.deuxfleurs.fr/)
- Review the [implementation plan](./01-IMPLEMENTATION-PLAN.md)
- Check Garage logs: `podman logs maagi-garage-dev`
- Verify configuration in `docker/garage/garage.toml`
