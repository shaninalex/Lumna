# ADR-0002: Authentication & Session Management Strategy

- **Status:** Accepted
- **Related issues:** [#20](https://gitlab.com/shaninalex/lumna/-/issues/20),
  [#22](https://gitlab.com/shaninalex/lumna/-/issues/22),
  [#25](https://gitlab.com/shaninalex/lumna/-/issues/25),
  [#29](https://gitlab.com/shaninalex/lumna/-/issues/29),
  [#42](https://gitlab.com/shaninalex/lumna/-/issues/42),
  [#43](https://gitlab.com/shaninalex/lumna/-/issues/43)

## Context

Lumna initially implemented authentication using a **JWT access token (15m) + opaque refresh token
(30d)** pair delivered via `HttpOnly` cookies. During the security review of
[#20](https://gitlab.com/shaninalex/lumna/-/issues/20), we identified structural issues in both the
backend (`modules/auth`, `adapters/ws`) and the Angular frontend (`apiInterceptor`,
`WebSocketService`):

- Refresh tokens were not rotated and had no reuse detection.
- Access JWTs could not be revoked on logout, session revocation, password change, or account
  deactivation (leaving up to a 15-minute blind window over HTTP and an indefinite window over
  WebSockets).
- Fixing instant revocation on JWTs requires hitting server-side state (or a revocation cache) on
  every request anyway, removing the main stateless benefit of JWTs.
- Rotating refresh tokens in a browser SPA introduces substantial client/server complexity:
  atomic rotation transactions, reuse-detection grace windows, multi-tab 401 refresh races, and
  WebSocket reconnect coordination.

Lumna is a **single modular monolith** serving an embedded same-origin Angular SPA. Until Phase 5
(remote CLI & AI agents), authentication is **browser-only**.

---

## Options Evaluated

### Option A: Stateful Opaque Server-Side Sessions (OWASP / GitHub / GitLab Web Style)

Issue a single high-entropy opaque session cookie backed by a `sessions` table in Lumna's database.

- **Pros:**
  - **Instant revocation** on logout, session revoke, password change, or account deactivation for
    both HTTP requests and WebSocket connections.
  - **Zero refresh-token complexity:** no `/auth/refresh` endpoint, no 401 retry/queue interceptor
    in Angular, no multi-tab or WebSocket rotation races.
  - **1:1 "Active Sessions" model:** each row represents a real user session with device/IP/activity
    metadata.
  - **Trivial re-authentication ("sudo mode"):** a `sudo_until` timestamp on the session row gates
    sensitive actions (password change, account deletion, later PAT creation).
  - Minimal DB cost (a single indexed hash lookup, trivially cached in memory with explicit
    invalidation on mutation).
- **Cons:**
  - Not suitable as a stateless cross-service token if Lumna were ever split into separate
    microservices without a shared session store (not a goal for Lumna's modular monolith).
  - Non-browser clients (CLI, scripts, AI agents) need a separate credential mechanism (PATs in
    Phase 5).

### Option B: Hardened JWT Access Token + Rotating Opaque Refresh Token (OAuth 2.0 / RFC 9700)

Keep the dual-token cookie model and implement full RFC 9700 refresh token rotation.

- **Pros:**
  - Aligns with OAuth 2.0 / OIDC Authorization Server semantics if external services or third-party
    clients need offline-verifiable tokens.
- **Cons:**
  - High implementation and operational complexity: family tracking, reuse detection with grace
    window (to avoid false logouts from concurrent tabs), `kid` signing key rotation, cross-tab
    frontend locking (`navigator.locks` / `BroadcastChannel`), and WebSocket refresh coordination.
  - Still requires server-side state/caching to enforce immediate revocation and account
    deactivation.

---

## Decision

We adopt **Option A: Stateful Opaque Server-Side Sessions** for all browser and WebSocket
authentication.

**Phased credential roadmap:**

1. **Phases 1–4 (Browser-only authentication):**
   - **Browser SPA, server-rendered web, and WebSockets** authenticate exclusively via stateful
     opaque session cookies.
   - **Self-written Google OAuth 2.0 / OIDC (Phase 2)** authenticates external identities via
     Authorization Code + PKCE (`S256`) + `state` + `nonce` (verified against Google JWKS) and
     issues the **exact same** Lumna server-side session through one `SessionIssuer`.
2. **Phase 5 (CLI, scripts & AI agents):**
   - Introduce **Personal Access Tokens (PATs)** (`lmn_pat_...`, `Authorization: Bearer ...`) stored
     hashed in a separate `personal_access_tokens` table with workspace scoping, permissions,
     expiration, and manual revocation.
3. **Phase 7+ (Future native/desktop/mobile clients, if needed):**
   - Evaluate Bearer session tokens or OAuth 2.0 + PKCE when native clients require it.

---

## Detailed Design

### 1. Cookie & Transport Security
- **Cookie name:** `__Host-lumna_session` when `serve.secure_cookies: true` (production),
  `lumna_session` in plain-HTTP local development.
- **Attributes:** `HttpOnly`, `Secure` (enforced in `env: prod`), `SameSite=Lax`, `Path=/`.
- **CSRF protection:** Retain Go stdlib `http.NewCrossOriginProtection()` middleware on all HTTP
  routes.
- **WebSockets ([#29](https://gitlab.com/shaninalex/lumna/-/issues/29)):** Enforce strict
  `CheckOrigin` matching the configured origin allowlist (never `return true`), and bind each
  connection to its `session_id` so revoking a session disconnects its WebSocket immediately.

### 2. Token Format, Hashing & Key Derivation
- **Session token format:** `lmn_ses_` + 32 bytes from `crypto/rand` encoded with
  `base64.RawURLEncoding`.
- **Storage hash:** `HMAC-SHA256(pepper, rawToken)` stored in `sessions.token_hash` (unique index).
  Plaintext tokens are returned once in `Set-Cookie` and never persisted or logged.
- **Key derivation (HKDF):** Derive purpose-specific subkeys from `secret_key` via **HKDF-SHA256**
  (e.g., `session-hmac`, `oauth-token-aead`) rather than reusing the raw secret across modules.
  Startup in `env: prod` must reject empty, short (`< 32` bytes), or example/default `secret_key`
  values.

### 3. Session Data Model (`sessions` table replacing `refresh_tokens`)
- `id`, `identity_id`, `token_hash` (unique)
- `auth_method` (e.g. `password`, `google_oauth`)
- `ip`, `user_agent`
- `created_at`, `last_seen_at`
- `idle_expires_at`, `absolute_expires_at`
- `sudo_until` (nullable timestamp for elevated/re-authenticated window)
- `revoked_at`, `revoked_reason` (`logout`, `user_revoked`, `password_changed`,
  `account_deactivated`, `account_deleted`, `rotated`)

### 4. Lifetimes, Rotation & Cleanup
- **Sliding idle expiry** (e.g. 7–14 days) + **hard absolute expiry** (e.g. 30 days). Update
  `last_seen_at` and extend `idle_expires_at` throttled (e.g. at most once per hour) to avoid
  write amplification.
- **Session rotation:** Issue a new session token and revoke the previous record on privilege
  transitions (login, password change, sudo elevation) to prevent session fixation.
- **Revocation vs. deletion:** End-user API exposes only **Revoke session** and **Revoke all other
  sessions** (no hard `DELETE` endpoint). Background cleanup runs **by default** and deletes rows
  past expiry + retention window via a single batched SQL `DELETE`.

### 5. Identity, Passwords & Sensitive Actions
- **Password hashing & policy:** Migrate to **Argon2id** and enforce NIST SP 800-63B length-based
  password rules inside the `identity` domain across every entrypoint (API, `/setup`, `/invitation`,
  CLI). Equalize login timing and avoid account-existence/active-status leaks
  ([#22](https://gitlab.com/shaninalex/lumna/-/issues/22)).
- **Re-authentication (`sudo_until`):** Password change and account deletion require verifying the
  current password (or an active `sudo_until` window). Account deletion also enforces workspace
  last-admin invariants ([#26](https://gitlab.com/shaninalex/lumna/-/issues/26)).
- **Event-driven revocation:** `identity` emits `PasswordChanged`, `IdentityDeactivated`, and
  `IdentityDeleted` events; `auth` revokes all other (or all) sessions and `realtime` closes their
  active WebSocket connections.

### 6. Invitations ([#25](https://gitlab.com/shaninalex/lumna/-/issues/25))
- Rely on DB-backed opaque invitation tokens (`workspace_invitations.token_hash`) and make user
  registration + invitation acceptance atomic, avoiding stateless JWT cookies carrying mutable
  invitation state.

### 7. Frontend Flow ([#42](https://gitlab.com/shaninalex/lumna/-/issues/42), [#43](https://gitlab.com/shaninalex/lumna/-/issues/43))
- Remove `/api/v1/auth/refresh`, the 401 refresh-queue interceptor, and `WebSocketService`
  refresh-on-reconnect calls.
- On HTTP `401` (outside auth endpoints), clear client session state and redirect to `/auth/login`.
- Replace the raw Refresh Tokens UI with an **Active Sessions** page showing device/user-agent, IP,
  `last_seen_at`, a "Current session" badge, "Revoke", and "Sign out all other sessions".

---

## Consequences

- **Simpler, more secure core:** Instant revocation and single-cookie session handling eliminate
  an entire class of frontend and concurrency bugs.
- **Deferred token machinery:** PATs and Bearer-token middleware are cleanly deferred to Phase 5,
  keeping Phases 1–4 focused on browser workflows, RBAC, collaboration, and Agile features.
- **Migration work:** `refresh_tokens` table, `core/secure` JWT codec for access tokens,
  `/api/v1/auth/refresh`, `/api/v1/sessions/refresh-tokens*`, and the Angular refresh interceptor
  will be replaced as part of [#20](https://gitlab.com/shaninalex/lumna/-/issues/20) and
  [#42](https://gitlab.com/shaninalex/lumna/-/issues/42).
