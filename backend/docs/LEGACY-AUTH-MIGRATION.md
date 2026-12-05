# Legacy identity migration — NestJS to Go

The supplied NestJS `User` entity stores `password`, `role`, `isActive`, `emailVerified`, profile fields and gamification counters. The Stage 2 schema deliberately renames and normalises these fields. Do not copy rows blindly or run the new migration on the legacy database.

## Field mapping

| Legacy NestJS `users` field | Courverse Go `users` / related records | Rule |
|---|---|---|
| `id` | `users.id` | Preserve UUID where valid. |
| `email` | `users.email` | Preserve original value; unique index uses `lower(trim(email))`. Detect and resolve collisions before import. |
| `username` | `users.username` | Preserve where unique; resolve case-sensitive or null collisions before import. |
| `password` | `users.password_hash` | Preserve bcrypt string initially. Go login verifies legacy bcrypt and upgrades it to Argon2id after successful authentication. Never attempt to reverse or plaintext-convert the hash. |
| `firstName`, `lastName` | `first_name`, `last_name` | Direct mapping after length validation. |
| `emailVerified=true` | `email_verified_at` | Use a documented legacy verification timestamp if available; if not, use a migration timestamp and record that provenance. |
| `emailVerified=false` | `email_verified_at=NULL` | Require a fresh email verification before login. Enqueue a new verification message after cutover. |
| `isActive=true` | `status='ACTIVE'` | Direct mapping. |
| `isActive=false` | `status='SUSPENDED'` | Preserve disabled access. |
| `role='learner'` | `LEARNER` | Direct mapping. |
| `role='admin'` | `ADMIN` | Import only after role audit. |
| `role='super_admin'` | `SUPER_ADMIN` | Import only after named-owner approval and audit. |
| `role='publisher'` | No automatic staff role | Do not grant `COURSE_AUTHOR` automatically. The old external publisher model is being removed; map to learner-level access unless the person is separately approved as internal staff. |
| `xp`, `level`, `streak`, weekly XP | Gamification records / future derived profile | Preserve through a separately validated migration. Do not silently discard or trust client-side aggregates. |
| `avatarUrl` | `avatar_storage_key` | Import the asset to controlled object storage and record its key; do not place arbitrary external URLs in a storage-key column. |
| `bio` | `bio` | Direct mapping after validation. |

## Authentication compatibility

The Go password verifier recognises legacy bcrypt prefixes `$2a$`, `$2b$` and `$2y$`. After a successful login, it hashes the submitted password with the configured Argon2id parameters and updates `password_hash`. Invalid passwords never trigger a rehash.

The migration must preserve the full encoded bcrypt hash exactly. Truncation, encoding changes or hash-field transformations make the credential unusable.

## Required rehearsal

1. Export a consistent snapshot of the legacy database.
2. Count all users by legacy role, active status and email verification status.
3. Identify duplicate normalised emails, usernames, malformed UUIDs and missing required values.
4. Import into an isolated PostgreSQL 17 target database.
5. Compare source and destination counts and sample records.
6. Verify known test accounts can authenticate with their original passwords and that bcrypt hashes upgrade to Argon2id.
7. Verify unverified and inactive users remain blocked.
8. Verify no publisher account gains internal author/reviewer/admin permissions without approval.
9. Reconcile XP and profile assets separately.
10. Record rejected rows and approved corrections; do not silently drop records.
11. Repeat the migration against a fresh snapshot before production cutover and document rollback.

No production data has been migrated by this Stage 2 package.
