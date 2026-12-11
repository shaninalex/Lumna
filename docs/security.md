# Security Architecture & Audit Checklist

Lumna is a self-hosted multi-workspace application handling private team plans, files, and
OAuth credentials. Security is a first-class requirement before v1.0.0 — tracked across
Phases 1–3 of [ROADMAP.md](../ROADMAP.md).

## Security Principles

1. **Fail closed:** Every command, query, HTTP route, and WebSocket subscription must require
   explicit authentication and authorization unless deliberately marked public. A bus command
   registered without a policy must fail at startup.
2. **Tenant isolation everywhere:** Every query and mutation must verify membership and role in
   the target `workspace_id` (and `project_id` when applicable). Never trust client-supplied IDs
   without ownership verification ([#11](https://gitlab.com/shaninalex/lumna/-/issues/11)).
3. **Self-written, transparent auth:** Authentication and Google OAuth 2.0 / OIDC are
   implemented directly in Go using standard cryptography and HTTP primitives rather than
   delegating identity to third-party SaaS platforms.
4. **Defense in depth:** Combine strict transport/cookie settings, CSRF protection, rate
   limiting, input validation, output sanitization, and least-privilege storage.

---

## Key Security Areas

### 1. Authentication & Sessions
- **Password hashing:** Argon2id (or bcrypt with strong cost) with constant-time verification;
  prevent login account enumeration ([#22](https://gitlab.com/shaninalex/lumna/-/issues/22)).
- **Self-written Google OAuth 2.0 / OIDC:**
  - Authorization Code flow with **PKCE (`S256`)**, cryptographically random `state` (CSRF
    binding via `HttpOnly` cookie), and `nonce`.
  - Verify Google ID tokens locally against Google's JWKS (issuer, audience, expiry, signature,
    `email_verified == true`).
  - Never auto-link an unverified email to an existing password account.
- **Sessions & tokens ([#20](https://gitlab.com/shaninalex/lumna/-/issues/20)):**
  - Short-lived access JWTs + opaque high-entropy refresh tokens stored hashed in DB.
  - Refresh token rotation with **reuse detection** (if a rotated token is replayed, revoke the
    entire token family).
  - Revoke active sessions on password change or account deactivation.
- **Personal Access Tokens (PATs) for CLI & AI agents:**
  - Prefix-identifiable tokens (e.g. `lmn_...`), stored hashed, scoped by workspace and
    permissions, with mandatory expiry or manual revocation.

### 2. Authorization (RBAC)
- Centralized policy middleware on `core/bus`.
- Roles: `owner` / `admin`, `member`, `viewer`/`guest` (plus future `extension` actor in Phase 6).
- Invariant: a workspace cannot lose its last admin ([#26](https://gitlab.com/shaninalex/lumna/-/issues/26)).
- WebSocket subscriptions verify workspace membership on connect and re-verify/disconnect on
  role removal or session revocation ([#29](https://gitlab.com/shaninalex/lumna/-/issues/29)).

### 3. HTTP, Cookies & Rate Limiting
- Cookies: `HttpOnly`, `Secure` (enforced in prod), `SameSite=Lax` (or `Strict` where compatible).
- CSRF protection on state-changing cookie-authenticated endpoints.
- Strict CORS allowlist (no wildcard `*` with credentials).
- Security headers: `Content-Security-Policy`, `X-Content-Type-Options: nosniff`,
  `X-Frame-Options: DENY`, `Referrer-Policy: strict-origin-when-cross-origin`, `HSTS` (when TLS).
- Rate limiting on `/auth/login`, `/auth/refresh`, `/setup`, invitations, and file uploads.

### 4. Attachments & User Content (XSS / Path Traversal)
- **Rich text & Markdown (descriptions, comments):** sanitize HTML strictly (allowlist tags and
  attributes, strip `javascript:` URIs and inline event handlers) before rendering.
- **File uploads:**
  - Detect MIME type from file bytes (do not trust client `Content-Type` or extension).
  - Enforce max file size and per-workspace storage quota.
  - Store blobs under opaque generated keys; never concatenate user filenames into disk paths.
  - Serve downloads with `Content-Disposition: attachment` (and block active SVG/HTML inline
    execution on the app origin).

### 5. Secrets & Operational Hygiene
- Never log passwords, JWTs, refresh tokens, OAuth client secrets, SMTP passwords, or raw
  database DSNs ([#40](https://gitlab.com/shaninalex/lumna/-/issues/40)); wrap sensitive fields in `secure.Secret`.
- Encrypt stored third-party OAuth tokens (e.g. Google Calendar refresh tokens) at rest using
  AEAD (`AES-256-GCM` or `XChaCha20-Poly1305`) with key rotation support.
- Protect `/setup` against race conditions and permanently disable it once initial setup completes ([#33](https://gitlab.com/shaninalex/lumna/-/issues/33)).

---

## Pre-v1.0.0 Security Audit Checklist

- [ ] Every command/query has a registered RBAC policy and tenant isolation test
- [ ] IDOR review across all REST API routes, WebSockets, and attachment downloads
- [ ] Google OAuth flow verified against CSRF (`state`), replay (`nonce`), PKCE, and account takeover
- [ ] Refresh token rotation, reuse detection, and session revocation tested
- [ ] Rate limiting enabled and tested on auth and public endpoints
- [ ] Markdown/HTML sanitization tested against XSS payloads
- [ ] File upload tested against path traversal, oversized bodies, polyglot/SVG XSS, and quota bypass
- [ ] Log output audited for accidental secret or PII leakage (#40)
- [ ] Production config validation refuses weak/default `secret_key` or `secure_cookies: false` in `env: prod`
- [ ] Automated `govulncheck` and `yarn audit` checks integrated into CI
