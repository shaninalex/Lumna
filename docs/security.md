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
See [ADR-0002: Authentication & Session Management](adr/0002-auth-and-sessions.md). Until Phase 5,
Lumna uses **browser session authentication only**.

- **Password hashing & policy:** Argon2id with constant-time verification and NIST SP 800-63B
  length rules enforced in the `identity` domain across all entrypoints (API, `/setup`,
  `/invitation`, CLI); prevent login account enumeration ([#22](https://gitlab.com/shaninalex/lumna/-/issues/22)).
- **Stateful opaque browser sessions ([#20](https://gitlab.com/shaninalex/lumna/-/issues/20)):**
  - Single `HttpOnly`, `SameSite=Lax`, `Path=/` cookie (`__Host-lumna_session` when `Secure: true`),
    backed by a `sessions` table. No access/refresh JWT pair for browser sessions.
  - 32-byte `crypto/rand` prefixed tokens (`lmn_ses_...`) stored hashed with `HMAC-SHA256` using
    an HKDF-derived pepper.
  - Sliding idle expiration + hard absolute lifetime; rotate session token on privilege changes
    (login, password change, sudo elevation).
  - Instant revocation on logout, session revoke, password change, or account deactivation across
    both HTTP requests and WebSocket connections.
  - Re-authentication / "sudo mode" (`sudo_until`) for sensitive actions (password change, account
    deletion).
  - Background cleanup of expired/revoked sessions enabled by default (no user-facing hard delete).
- **Self-written Google OAuth 2.0 / OIDC (Phase 2):**
  - Authorization Code flow with **PKCE (`S256`)**, cryptographically random `state` (CSRF
    binding via `HttpOnly` cookie), and `nonce`.
  - Verify Google ID tokens locally against Google's JWKS (issuer, audience, expiry, signature,
    `email_verified == true`).
  - Never auto-link an unverified email to an existing password account.
  - Issues the same stateful Lumna browser session via `SessionIssuer`.
- **Personal Access Tokens (PATs) for CLI & AI agents (Phase 5):**
  - Introduced in Phase 5 alongside remote CLI mode; prefix-identifiable tokens (`lmn_pat_...`),
    sent via `Authorization: Bearer`, stored hashed, scoped by workspace and permissions, with
    expiration and manual revocation.

### 2. Authorization (RBAC)
- Centralized policy middleware on `core/bus`.
- Roles: `owner` / `admin`, `member`, `viewer`/`guest` (plus future `extension` actor in Phase 6).
- Invariant: a workspace cannot lose its last admin ([#26](https://gitlab.com/shaninalex/lumna/-/issues/26)).
- WebSocket subscriptions verify workspace membership on connect and re-verify/disconnect on
  role removal or session revocation ([#29](https://gitlab.com/shaninalex/lumna/-/issues/29)).

### 3. HTTP, Cookies, WebSockets & Rate Limiting
- Cookies: `__Host-` prefix in prod, `HttpOnly`, `Secure` (enforced in prod), `SameSite=Lax`.
- CSRF protection via `http.NewCrossOriginProtection()` on state-changing cookie-authenticated
  endpoints.
- WebSockets: strict `CheckOrigin` validation against allowed origins (no allow-all) and
  session-bound disconnect on revocation ([#29](https://gitlab.com/shaninalex/lumna/-/issues/29)).
- Strict CORS allowlist (no wildcard `*` with credentials).
- Security headers: `Content-Security-Policy`, `X-Content-Type-Options: nosniff`,
  `X-Frame-Options: DENY`, `Referrer-Policy: strict-origin-when-cross-origin`, `HSTS` (when TLS).
- Rate limiting on `/auth/login`, `/setup`, invitations, and file uploads.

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
- Derive purpose-specific subkeys from `secret_key` via **HKDF-SHA256** (`session-hmac`,
  `oauth-token-aead`, etc.) rather than reusing one raw secret across modules.
- Never log passwords, session tokens, PATs, OAuth client secrets, SMTP passwords, or raw
  database DSNs ([#40](https://gitlab.com/shaninalex/lumna/-/issues/40)); wrap sensitive fields in `secure.Secret`.
- Encrypt stored third-party OAuth tokens (e.g. Google Calendar refresh tokens) at rest using
  AEAD (`AES-256-GCM` or `XChaCha20-Poly1305`) with key rotation support.
- Protect `/setup` against race conditions and permanently disable it once initial setup completes ([#33](https://gitlab.com/shaninalex/lumna/-/issues/33)).

---

## Pre-v1.0.0 Security Audit Checklist

- [ ] Every command/query has a registered RBAC policy and tenant isolation test
- [ ] IDOR review across all REST API routes, WebSockets, and attachment downloads
- [ ] Google OAuth flow verified against CSRF (`state`), replay (`nonce`), PKCE, and account takeover
- [ ] Stateful session lifecycle (sliding/absolute expiry, rotation on privilege change, instant HTTP & WS revocation, sudo-mode re-auth) tested
- [ ] Personal Access Tokens (Phase 5) verified for workspace scoping, permissions, expiration, and revocation
- [ ] Rate limiting enabled and tested on auth and public endpoints
- [ ] Markdown/HTML sanitization tested against XSS payloads
- [ ] File upload tested against path traversal, oversized bodies, polyglot/SVG XSS, and quota bypass
- [ ] Log output audited for accidental secret or PII leakage (#40)
- [ ] Production config validation refuses weak/default `secret_key` or `secure_cookies: false` in `env: prod`
- [ ] Automated `govulncheck` and `yarn audit` checks integrated into CI
