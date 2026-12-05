#!/usr/bin/env bash
set -Eeuo pipefail

# Creates a consistent custom-format PostgreSQL backup and integrity sidecars.
# In production, age encryption is mandatory; set BACKUP_AGE_RECIPIENT.

: "${DATABASE_URL:?DATABASE_URL must be set}"
BACKUP_DIR="${BACKUP_DIR:-./backups}"
APP_ENV="${APP_ENV:-development}"
STAMP="$(date -u +%Y%m%dT%H%M%SZ)"
mkdir -p -- "$BACKUP_DIR"
chmod 700 "$BACKUP_DIR"
if [[ "$APP_ENV" == "production" && -z "${BACKUP_AGE_RECIPIENT:-}" ]]; then
  echo "Production backups must be encrypted; set BACKUP_AGE_RECIPIENT" >&2
  exit 1
fi
if [[ -n "${BACKUP_AGE_RECIPIENT:-}" ]]; then
  command -v age >/dev/null || { echo "age is required when BACKUP_AGE_RECIPIENT is set" >&2; exit 1; }
fi

TMP_DIR="$(mktemp -d "${TMPDIR:-/tmp}/courverse-backup.XXXXXX")"
cleanup() { rm -rf -- "$TMP_DIR"; }
trap cleanup EXIT INT TERM

DB_NAME="$(psql "$DATABASE_URL" -X -A -t -v ON_ERROR_STOP=1 -c 'SELECT current_database()')"
[[ -n "$DB_NAME" ]] || { echo "Could not determine database name" >&2; exit 1; }
SAFE_DB="$(printf '%s' "$DB_NAME" | tr -c 'A-Za-z0-9_.-' '_')"
BASE="courverse-${SAFE_DB}-${STAMP}"
DUMP="$TMP_DIR/${BASE}.dump"
MANIFEST="$TMP_DIR/${BASE}.manifest"

pg_dump "$DATABASE_URL" --format=custom --no-owner --no-acl --file="$DUMP"
pg_restore --list "$DUMP" >/dev/null
{
  printf 'application=courverse\n'
  printf 'database=%s\n' "$DB_NAME"
  printf 'created_at_utc=%s\n' "$STAMP"
  printf 'format=postgres-custom\n'
  printf 'encrypted=%s\n' "$([[ -n "${BACKUP_AGE_RECIPIENT:-}" ]] && echo true || echo false)"
  printf 'pg_dump_version=%s\n' "$(pg_dump --version)"
} > "$MANIFEST"

if [[ -n "${BACKUP_AGE_RECIPIENT:-}" ]]; then
  age -r "$BACKUP_AGE_RECIPIENT" -o "$TMP_DIR/${BASE}.dump.age" "$DUMP"
  cp "$MANIFEST" "$TMP_DIR/${BASE}.manifest"
  (cd "$TMP_DIR" && sha256sum "${BASE}.dump.age" > "${BASE}.dump.age.sha256")
  install -m 600 "$TMP_DIR/${BASE}.dump.age" "$BACKUP_DIR/"
  install -m 600 "$TMP_DIR/${BASE}.dump.age.sha256" "$BACKUP_DIR/"
  install -m 600 "$MANIFEST" "$BACKUP_DIR/"
  OUTPUT="$BACKUP_DIR/${BASE}.dump.age"
else
  (cd "$TMP_DIR" && sha256sum "${BASE}.dump" > "${BASE}.dump.sha256")
  install -m 600 "$DUMP" "$BACKUP_DIR/"
  install -m 600 "$TMP_DIR/${BASE}.dump.sha256" "$BACKUP_DIR/"
  install -m 600 "$MANIFEST" "$BACKUP_DIR/"
  OUTPUT="$BACKUP_DIR/${BASE}.dump"
fi
printf 'Backup created: %s\n' "$OUTPUT"
