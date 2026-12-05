# Frontend end-to-end testing

The production dependency lockfile intentionally does not include Playwright. CI and local E2E setup install the pinned runner as a temporary development tool so the application dependency graph remains unchanged.

Requirements: Node.js `>=22.22.1`.

From `frontend/`:

```powershell
npm ci
npm run e2e:setup
npm run typecheck
npm run typecheck:e2e
npm run lint
npm test
npm run build
npm run e2e
```

`e2e:setup` installs `@playwright/test@1.65.2` without changing `package.json` or `package-lock.json`, then installs Chromium. CI performs the same runner installation and runs the application and E2E TypeScript checks separately.

Playwright tests currently mock API responses. They validate browser journeys and client-side boundaries; they do not prove live Go API, database, Stripe or Paystack integration.
