# Frontend integration contract — Stage 2

The old Next.js client currently reads and writes `access_token` in sessionStorage/localStorage, creates a JavaScript-readable `accessToken` cookie and sends a Bearer header. That is not compatible with the new security contract and must be removed during frontend integration.

Target behaviour:

1. Set Axios `withCredentials: true`.
2. Do not read or write access/refresh tokens in browser storage.
3. Login and registration success must consume the new response shape. Registration returns `202` and does not authenticate the user until email verification is complete.
4. After login or page reload, call `GET /api/v1/auth/me` to hydrate the UI session.
5. On `401`, call `POST /api/v1/auth/refresh` once (single-flight), relying on the HttpOnly refresh cookie; retry the original request once.
6. Logout calls the backend before clearing local user state. The backend revokes the session and clears cookies.
7. Browser requests that send cookies must originate from an allowed origin. Configure `CORS_ALLOWED_ORIGINS` to the exact frontend origin(s).
8. Remove middleware that decodes the old JavaScript-readable cookie for authorization. Next.js middleware can provide UX routing, but the Go API remains the authority.
9. Update role types from publisher terminology to the Courverse staff roles. Do not infer staff permissions solely from a role label in the browser.

Do not return the JWT in JSON as a temporary compatibility shortcut. That would reintroduce the exposure Stage 2 is designed to remove.

## Verification and password-reset links

The SMTP worker sends one-time tokens in the query string to `/verify-email?token=...` and `/reset-password?token=...`. The current frontend pages are visual placeholders and do not yet consume these tokens. During frontend integration:

- Read the token once from the query string and immediately remove it from browser history with `history.replaceState` before loading analytics or third-party resources.
- POST the verification token to `/api/v1/auth/verify-email`.
- Keep the password-reset token in component memory only and POST it with the new password to `/api/v1/auth/reset-password`.
- Never log, persist, send to analytics, or expose the token to unrelated scripts.
- Show expired/invalid token states and provide a safe route back to sign-in or the recovery flow.
