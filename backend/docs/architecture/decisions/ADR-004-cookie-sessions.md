# ADR-004 — HttpOnly cookie sessions with rotating refresh tokens

- Status: Accepted for Stage 2
- Context: The existing frontend stores bearer tokens in JavaScript-accessible storage. This increases the impact of XSS and complicates refresh-token theft detection.
- Decision: Issue a short-lived HMAC-SHA256 access JWT in an HttpOnly cookie and a random opaque refresh token in a more narrowly scoped HttpOnly cookie. Store only a SHA-256 hash of refresh tokens. Rotate on every refresh, retain revoked token-family history, and revoke the family on refresh-token reuse.
- Consequences: The frontend must use credentialed requests and hydrate via `/auth/me`. Browser storage must not contain access or refresh tokens. Unsafe cookie-authenticated requests require a trusted Origin. Concurrent refresh requests must be single-flight in the client.
