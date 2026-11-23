# Garage S3 Storage Configuration

## Files
- `garage.toml` - Garage S3-compatible storage configuration
- `Dockerfile` - Garage container definition

## Configuration Details

This config is **service-specific** and tightly coupled to the Garage container.

**Path**: `docker/garage/garage.toml`
**Deployment**: Copied by CI/CD to `/opt/maagi/storage/garage/garage.toml` on VPS
**Referenced by**: `.github/workflows/deploy-vps-self-hosted.yml`

## Documentation
See [S3 Storage Documentation](../../docs/implementation/s3-support/) for complete setup guide.

## Important Notes
- This file is **NOT** in the shared `configs/` directory
- It stays here because it's specific to the Garage service
- CI/CD workflows reference this file directly
- Changes require VPS Garage service restart
