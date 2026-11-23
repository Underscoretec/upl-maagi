{{ with secret "secret/data/maagi/database" -}}
DB_PASSWORD={{ .Data.data.password }}
POSTGRES_PASSWORD={{ .Data.data.password }}
DB_APP_PASSWORD={{ .Data.data.app_password }}
{{- end }}
{{ with secret "secret/data/maagi/s3-backup" -}}
S3_BACKUP_ACCESS_KEY={{ .Data.data.access_key }}
S3_BACKUP_SECRET_KEY={{ .Data.data.secret_key }}
S3_ACCESS_KEY_ID={{ .Data.data.access_key }}
S3_SECRET_ACCESS_KEY={{ .Data.data.secret_key }}
{{- end }}
