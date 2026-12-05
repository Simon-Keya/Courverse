#!/usr/bin/env bash
set -Eeuo pipefail

BACKUP_DIR="${BACKUP_DIR:-./backups}"
RETENTION_DAYS="${BACKUP_RETENTION_DAYS:-30}"
[[ "$RETENTION_DAYS" =~ ^[1-9][0-9]*$ ]] || { echo "BACKUP_RETENTION_DAYS must be a positive integer" >&2; exit 2; }
[[ -d "$BACKUP_DIR" ]] || { echo "Backup directory does not exist: $BACKUP_DIR"; exit 0; }

# Only delete files matching this application's exact backup naming convention.
find "$BACKUP_DIR" -maxdepth 1 -type f \
  \( -name 'courverse-*.dump' -o -name 'courverse-*.dump.age' -o -name 'courverse-*.dump.sha256' -o -name 'courverse-*.dump.age.sha256' -o -name 'courverse-*.manifest' \) \
  -mtime "+$RETENTION_DAYS" -print -delete
