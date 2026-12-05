#!/usr/bin/env bash
set -Eeuo pipefail

# Destructive restore. Requires an explicit database-name confirmation.
if [[ $# -ne 2 || "$2" != --confirm-target=* ]]; then
  echo "Usage: $0 <backup.dump|backup.dump.age> --confirm-target=<database-name>" >&2
  exit 2
fi
BACKUP_INPUT="$1"
CONFIRM_TARGET="${2#--confirm-target=}"
: "${DATABASE_URL:?DATABASE_URL must be set}"
[[ -f "$BACKUP_INPUT" ]] || { echo "Backup file not found: $BACKUP_INPUT" >&2; exit 1; }
[[ -n "$CONFIRM_TARGET" ]] || { echo "A non-empty --confirm-target is required" >&2; exit 2; }

TARGET_DB="$(psql "$DATABASE_URL" -X -A -t -v ON_ERROR_STOP=1 -c 'SELECT current_database()')"
if [[ "$TARGET_DB" != "$CONFIRM_TARGET" ]]; then
  echo "Refusing restore: connected database '$TARGET_DB' does not match confirmation '$CONFIRM_TARGET'" >&2
  exit 1
fi

TMP_DIR="$(mktemp -d "${TMPDIR:-/tmp}/courverse-restore.XXXXXX")"
cleanup() { rm -rf -- "$TMP_DIR"; }
trap cleanup EXIT INT TERM

SIDECAR="${BACKUP_INPUT}.sha256"
[[ -f "$SIDECAR" ]] || { echo "Missing checksum sidecar: $SIDECAR" >&2; exit 1; }
(cd "$(dirname "$BACKUP_INPUT")" && sha256sum -c "$(basename "$SIDECAR")")

if [[ "$BACKUP_INPUT" == *.age ]]; then
  command -v age >/dev/null || { echo "age is required to decrypt this backup" >&2; exit 1; }
  : "${BACKUP_AGE_IDENTITY:?Set BACKUP_AGE_IDENTITY to the age identity file path}"
  [[ -f "$BACKUP_AGE_IDENTITY" ]] || { echo "Age identity file not found" >&2; exit 1; }
  age -d -i "$BACKUP_AGE_IDENTITY" -o "$TMP_DIR/restore.dump" "$BACKUP_INPUT"
  DUMP="$TMP_DIR/restore.dump"
else
  DUMP="$BACKUP_INPUT"
fi

pg_restore --list "$DUMP" >/dev/null
MANIFEST="${BACKUP_INPUT%.dump}"
MANIFEST="${MANIFEST%.age}.manifest"
if [[ -f "$MANIFEST" ]]; then
  SOURCE_DB="$(sed -n 's/^database=//p' "$MANIFEST" | head -n 1)"
  if [[ -n "$SOURCE_DB" && "$SOURCE_DB" != "$TARGET_DB" && "${RESTORE_ALLOW_CROSS_DATABASE:-false}" != "true" ]]; then
    echo "Refusing cross-database restore: backup source '$SOURCE_DB', target '$TARGET_DB'. Set RESTORE_ALLOW_CROSS_DATABASE=true only after review." >&2
    exit 1
  fi
fi
echo "WARNING: this will replace objects in database '$TARGET_DB'."
if [[ "${RESTORE_NONINTERACTIVE_CONFIRM:-}" != "$TARGET_DB" ]]; then
  read -r -p "Type the database name '$TARGET_DB' to continue: " typed
  [[ "$typed" == "$TARGET_DB" ]] || { echo "Restore cancelled" >&2; exit 1; }
fi
pg_restore --dbname="$DATABASE_URL" --clean --if-exists --no-owner --no-acl --exit-on-error "$DUMP"
printf 'Restore completed for database: %s\n' "$TARGET_DB"
