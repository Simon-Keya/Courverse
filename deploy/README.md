# Courverse production deployment bundle

This is a production-oriented single-host Compose topology for the existing Go modular monolith and Next.js SSR frontend. PostgreSQL and S3-compatible object storage are external managed services. The API and worker are separate processes built from the same Go module/image; they are not separate microservices.

## Topology

- `web`: Next.js 15 standalone server, bound to host loopback port 3000.
- `api`: Go API, bound to host loopback port 8080.
- `worker`: Go transactional-outbox worker, no public port.
- `migrate`: one-shot migration job; API and worker wait for successful completion.
- PostgreSQL 17+ is external and must require TLS.
- S3-compatible storage and ClamAV are external/private services when course asset storage is enabled.
- Caddy (or an equivalent managed ingress) terminates public TLS and proxies the two host-loopback ports.

## First deployment

1. Provision a Linux host with Docker Engine and the Compose plugin, persistent encrypted storage for operational artifacts, and a host firewall. Permit inbound 80/443 only (plus tightly controlled SSH); do not expose 3000/8080/5432/9000/3310 publicly.
2. Provision managed PostgreSQL 17+, private S3-compatible storage, ClamAV, SMTP, and DNS records for the frontend and API. Enable database TLS and obtain the provider CA certificate.
3. Copy `.env.production.example` to `.env.production`; create `secrets/postgres-ca.pem`; set its path in `POSTGRES_CA_FILE`. Keep both files out of version control. Restrict `.env.production` with `chmod 600`; the CA certificate is not a secret and must be readable by the non-root API/worker user (for example `chmod 644`).
4. Replace every placeholder. Use independent high-entropy values for `ACCESS_TOKEN_SECRET` and `OUTBOX_ENCRYPTION_KEY`. URL-encode special characters in the PostgreSQL username/password. Do not add Kenya to Stripe allowlists unless the actual Stripe merchant account supports the relevant country/currency. Configure Paystack only after the Kenyan merchant account is approved.
5. Run the fail-closed environment validator before building. It rejects placeholders, weak/reused secrets, missing CA files, non-HTTPS origins, untrusted/invalid proxy configuration, incomplete SMTP/storage/payment settings, and invalid PostgreSQL TLS configuration:

   ```sh
   python3 deploy/validate-production-env.py deploy/.env.production
   ```

6. Confirm DNS and HTTPS ingress. The API CORS origin must exactly match the browser frontend origin. `COOKIE_DOMAIN` may be set to the shared parent domain that covers both sibling hosts (for example `courverse.example.com` for `courverse.example.com` and `api.courverse.example.com`); otherwise leave it empty and validate host-only cookie behavior.
7. Back up any existing database before first migration. Validate Compose configuration and build images:

   ```sh
   docker compose --env-file deploy/.env.production -f deploy/compose.production.yml config
   docker compose --env-file deploy/.env.production -f deploy/compose.production.yml build --pull
   ```

8. Apply migrations as a controlled release step:

   ```sh
   docker compose --env-file deploy/.env.production -f deploy/compose.production.yml run --rm migrate
   ```

   Confirm the migration table and schema version against all migrations `000001` through `000007` before starting application traffic.
9. Start the application:

   ```sh
   docker compose --env-file deploy/.env.production -f deploy/compose.production.yml up -d api worker web
   docker compose --env-file deploy/.env.production -f deploy/compose.production.yml ps
   ```

10. Configure Caddy from `Caddyfile.example` (after replacing example hostnames), validate and reload it. Confirm `https://<site>/api/health` and `https://<api>/health/ready` through the intended public routes.
11. Bootstrap the first Super Admin exactly once. Do this interactively in a controlled shell; do not place bootstrap credentials in the persistent production env file:

   ```sh
   read -r -p 'Admin email: ' BOOTSTRAP_ADMIN_EMAIL
   read -r -p 'Admin username: ' BOOTSTRAP_ADMIN_USERNAME
   read -r -s -p 'Temporary admin password: ' BOOTSTRAP_ADMIN_PASSWORD; echo
   export BOOTSTRAP_ADMIN_EMAIL BOOTSTRAP_ADMIN_USERNAME BOOTSTRAP_ADMIN_PASSWORD
   docker compose --env-file deploy/.env.production -f deploy/compose.production.yml run --rm \
     --no-deps --entrypoint /app/bootstrap-admin api
   unset BOOTSTRAP_ADMIN_EMAIL BOOTSTRAP_ADMIN_USERNAME BOOTSTRAP_ADMIN_PASSWORD
   ```

   Change the temporary password immediately after first login, store recovery procedures securely, and confirm the operator account is protected by the organization's available identity controls. Never run bootstrap again once an active Super Admin exists.
12. Run the release acceptance list in `RELEASE-READINESS.md`. Do not enable real payment markets until provider account approval, webhook configuration, sandbox reconciliation and operator ownership are confirmed.

## Subsequent releases

1. Review release notes and migration diffs; back up PostgreSQL and verify the backup checksum/decryption path.
2. Build immutable images from a reviewed commit SHA. Pin deployment image digests in your deployment process after the first verified build.
3. Run `migrate` as a one-shot step, inspect its exit code and migration table, then update API, worker and web together.
4. Verify readiness, logs, outbox processing, asset scan health, payment webhook receipt and learner journeys.
5. Keep the previous known-good image digests available for rollback. Do not automatically run down migrations as an application rollback; restore/forward-fix only under an approved database recovery plan.

## Important configuration notes

- The frontend's `NEXT_PUBLIC_API_URL` and `NEXT_PUBLIC_SITE_URL` are build-time values. Changing them requires rebuilding the web image.
- `DATABASE_URL` must use `sslmode=verify-full` with the provider CA path where supported. The example mounts the CA at `/run/secrets/postgres-ca.pem` for API, worker and migration containers.
- `TRUSTED_PROXY_CIDRS` must describe only the actual ingress peer as seen by the API. Determine the source address from the real host/network path before completing the environment file; host Caddy reaching a container through a published port may be seen as a bridge-gateway address, not `127.0.0.1`. Never trust the entire Docker bridge or arbitrary forwarded headers. The validator requires at least one verified CIDR.
- Storage is intentionally not bundled into production Compose. Use a private managed S3-compatible service and private ClamAV endpoint. The bucket must not permit anonymous reads/writes.
- Stripe is the primary international provider, subject to explicit country and currency allowlists. Paystack is the Kenya-specific M-Pesa/card alternative. Learning and enrolment remain free by default; certificate purchase is optional.
- The production Compose file does not publish PostgreSQL, MinIO or ClamAV ports. Never add public bindings for these services.
- Compose secrets via `.env.production` are a deployment convenience, not a dedicated secret manager. Prefer your host/cloud secret manager and ensure backups, CI logs and support bundles never include secret values.

### Validate deployment configuration regression tests

The validator's fail-closed behavior has a local Python regression suite. Run it from the repository root before preparing a production environment file:

```bash
python3 -m unittest discover -s deploy/tests -v
```

These tests use temporary dummy configuration and a PEM-framed test fixture; they do not validate a real PostgreSQL CA chain or connect to production services.
