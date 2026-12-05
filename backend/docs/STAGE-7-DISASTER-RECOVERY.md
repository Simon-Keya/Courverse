# Courverse database backup and recovery runbook

This runbook is an operator procedure, not a claim that a recovery drill has passed. Backups must be stored outside the database host and outside the application deployment account. Use an object-storage bucket with private access, versioning/object lock where available, and a separate backup encryption key custodian.

## Requirements

- PostgreSQL client tools (`pg_dump`, `pg_restore`, `psql`) matching or newer than the server major version.
- `DATABASE_URL` for the intended database; use TLS (`sslmode=verify-full`) for production.
- A dedicated backup directory with restrictive permissions.
- `age` installed and `BACKUP_AGE_RECIPIENT` set for production backups. Store the matching age identity separately from the backup storage and application secrets.
- A tested off-host copy process. The scripts create local backup artifacts only; they do not upload to cloud storage.

## Create a backup

```bash
cd backend
export APP_ENV=production
export DATABASE_URL='postgres://.../courverse?sslmode=verify-full'
export BACKUP_DIR=/var/backups/courverse
export BACKUP_AGE_RECIPIENT='age1...'
./ops/backup-postgres.sh
```

The script creates a PostgreSQL custom-format archive, validates its table of contents, writes a SHA-256 sidecar and a non-secret manifest, and applies mode `0600` to artifacts. Production mode refuses to create an unencrypted backup. Copy the archive, checksum and manifest to a separate private backup location; verify the checksum again after transfer. Do not put database credentials or encryption identities in the backup directory.

## Restore (destructive)

Restore into an isolated recovery database first. Confirm the target database name twice and preserve the original database until application smoke tests pass.

```bash
export DATABASE_URL='postgres://.../courverse_restore?sslmode=verify-full'
export BACKUP_AGE_IDENTITY=/secure/offline/backup-identity.txt
./ops/restore-postgres.sh /var/backups/courverse/courverse-courverse-20261203T120000Z.dump.age --confirm-target=courverse_restore
```

The restore script validates the checksum, decrypts encrypted archives, validates the archive catalog, checks the source database manifest, and requires typing the exact target database name before applying `pg_restore --clean --if-exists`. For a reviewed cross-database recovery, set `RESTORE_ALLOW_CROSS_DATABASE=true`; the target-name confirmation remains mandatory. For automation only, `RESTORE_NONINTERACTIVE_CONFIRM` must exactly equal the target database name. Never set that variable in a general-purpose shell profile.

## Retention

```bash
BACKUP_DIR=/var/backups/courverse BACKUP_RETENTION_DAYS=30 ./ops/prune-backups.sh
```

The prune script deletes only files matching Courverse backup naming patterns and older than the configured number of days. Schedule it only after confirming off-host copies and retention policy. Do not use the local directory as the only backup copy.

## Recovery objectives and drills

Product owners must approve explicit RPO/RTO targets before launch. Until those are agreed, do not advertise a recovery guarantee. At minimum, run a quarterly restore drill and after major schema/storage changes:

1. Select a recent backup and verify its checksum and encryption.
2. Restore to a clean isolated PostgreSQL instance of the supported major version.
3. Apply no additional migrations until the restored schema and migration version are recorded.
4. Start API and worker against the isolated database with test-only credentials.
5. Verify login, course catalogue, enrolments/progress, certificates, payment ledger consistency, outbox state, and admin audit history.
6. Record elapsed restore time, backup age, row-count/sample integrity checks, failures, and corrective actions.
7. Destroy the isolated recovery environment securely after sign-off.

Database backups do not include S3/MinIO course assets. Configure object versioning/replication and test object recovery separately. Payment provider events are not a substitute for database backups; reconcile restored payment state with Stripe and Paystack before reopening certificate fulfillment.
