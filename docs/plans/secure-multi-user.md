# Plan: Secure multi-user (approved 2026-12-04, parked)

Parked while "Metadata and artwork" is built. Resume after it.

## Goal
Make Skein safe to run for a household or small group behind a public hostname: admins manage accounts and decide who sees which libraries, every API path (native and Jellyfin) enforces that the same way, and the login surface resists guessing and takeover.

## Constraints
- One shared enforcement point: access filtering lives in internal/catalog and internal/auth, never duplicated in native/ or compat/jellyfin.
- Contract-first: new native endpoints go in api/openapi/skein.yaml; publicOps drift test stays green.
- Small files, typed SQL via sqlc, new migration (no edits to earlier ones).
- Stateless API pods: anything revocation-related must work across pods within the 30 s cache window, or bump a per-user version to invalidate faster.

## Acceptance
- go vet + go test pass; web `npm run check` 0 errors; scripts/smoke.sh passes.
- Setup: POST /api/v1/setup without the setup code from server logs or /config/setup-code returns 403; with it, 200. The code file is deleted after setup.
- Admin can create, list, disable, delete users, reset passwords, toggle admin, and set library access. Non-admin gets 403 on all of these.
- User A with access only to Movies: native and Jellyfin listings, item-by-id, latest, search, seasons, episodes return nothing from TV (item-by-id = 404, not 403, so ids don't leak).
- Disabling/deleting a user or changing a password kills their sessions on every pod within 30 s; the user's own other sessions end on password change.
- Login throttle: 10 failures per user+IP in 15 min returns 429 with Retry-After, on both /api/v1/login and /Users/AuthenticateByName; successful login is not slowed. Client IP comes from X-Forwarded-For only when the peer is in SKEIN_TRUSTED_PROXIES.
- Last admin cannot be demoted, disabled or deleted (409).
- Security headers on /web/: CSP (self only), X-Content-Type-Options, Referrer-Policy, frame-ancestors none. JSON APIs send nosniff.

## Non-goals
- OIDC/SSO, 2FA, parental ratings, per-user watch state (lands with M2 playback), Quick Connect.

## Decisions
- New users get all libraries unless the admin narrows access.
- Non-admins may change only their own password; display name is admin-managed.

## Steps
- [x] Debug: Movies library empty during scan (fixed in 89e64e7, scanner streams results)
- [ ] Migration: users.disabled, users.auth_version, user_library_access (user_id, library_id), users.all_libraries bool default true, login_failures table (key, count, window_start)
- [ ] auth: setup code (generated to /config/setup-code + logged at startup while setup is pending; constant-time compare)
- [ ] auth: user admin service (create, update, disable, delete, reset password, last-admin guard) with session revocation and cache invalidation via auth_version
- [ ] auth: login throttle in Postgres (shared across pods) + trusted-proxy client IP helper in httpserver
- [ ] auth: Principal carries allowed library ids (or "all"); catalog.Query gets an Access filter applied in where() and in Item/Library lookups
- [ ] native API: /api/v1/users CRUD, /api/v1/users/{id}/libraries, /api/v1/me/password; spec + regen
- [ ] jellyfin: AuthenticateByName throttle, Items/Views/Latest/Shows respect access; GET /Users/{id} for another id = admin only; GET /Users (admin)
- [ ] httpserver: security-headers middleware
- [ ] web: setup asks for setup code; Admin > Users page (create, access checkboxes, disable, reset); Account > change password
- [ ] compose: `user:` from SKEIN_UID/SKEIN_GID and README note on bind-dir ownership
- [ ] Tests: unit tests for throttle, access where-clause, last-admin guard; smoke.sh extended with a second user + access checks
- [ ] Rebuild, redeploy on Devbox, verify via skein.pilbeams.net, commit
