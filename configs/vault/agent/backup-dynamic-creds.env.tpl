{{ with secret "database/creds/maagi-backup-dynamic" -}}
# Standard libpq environment variables
PGUSER={{ .Data.username }}
PGPASSWORD={{ .Data.password }}
# postgres-backup-s3 image variables
POSTGRES_USER={{ .Data.username }}
POSTGRES_PASSWORD={{ .Data.password }}
{{- end }}
