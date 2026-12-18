# Security Architecture & Hardening

**Language / Idioma:** 🇺🇸 **English** | [🇧🇷 Português (Brasil)](pt-BR/SECURITY.md)

## Trust Boundaries

MyCams separates the **untrusted network edge** (browsers, mobile apps, Cloudflare Tunnel) from the **internal Docker control & media networks**:

1. **Public / Tunnel Entry (`mycams-app:8080`):**
   - Terminates HTTPS via `cloudflared` (or LAN HTTP locally).
   - Every `/api` route except `/api/health`, `/api/auth/setup-status`, `/api/auth/setup`, and `/api/auth/login` requires valid JWT verification (`RequireAuth`).
   - Administrative endpoints (cameras, NVRs, discovery, users, audit logs, cloud accounts) additionally enforce `RequireAdmin`.
   - HTTP responses include strict security headers (`X-Content-Type-Options: nosniff`, `X-Frame-Options: DENY`, `Referrer-Policy: no-referrer`, `Permissions-Policy`, and `Content-Security-Policy`).
2. **Internal Data Plane (`go2rtc:1984`, `postgres:5432`):**
   - Bound only to the internal `mycams-net` Docker bridge (or `127.0.0.1` when using `docker-compose.lan.yml`).
   - Never exposed directly to browsers or mobile clients.

---

## Cryptography & Authentication

| Secret / Credential | Mechanism | Details |
| :--- | :--- | :--- |
| **User passwords** | **Argon2id** | `m=65536` (64 MiB), `t=3`, `p=2`, 16-byte `crypto/rand` salt (`internal/auth/password.go`) |
| **Camera / NVR / Cloud secrets & TOTP keys** | **AES-256-GCM** | `enc:v1:` envelope with 256-bit key derived via `SHA-256(APP_SECRET)` and random 96-bit nonce (`internal/crypto/cipher.go`) |
| **Session tokens** | **HS256 JWT** | 7-day TTL (`internal/auth/jwt.go`), `HttpOnly` + `SameSite=Lax` + auto `Secure` cookie for Web, `Authorization: Bearer` for Mobile |
| **2FA** | **TOTP (RFC 6238)** | 6-digit SHA-1 codes with ±1 step window (`internal/auth/totp.go`) |

### Session & Setup Protections
- `RequireAuth` verifies the JWT signature and checks the live `users` table row on every request, refreshing `Role` and `Username` from the DB so deleted users or demoted admins lose access immediately.
- Initial setup (`POST /api/auth/setup`) is protected by an atomic mutex (`setupMu`) preventing concurrent admin registration races.
- Login is rate-limited both per trusted client IP (`ip:<addr>`) and per account (`user:<username>`). `CF-Connecting-IP` and `X-Forwarded-For` headers are trusted **only** when the direct TCP peer is a loopback or private RFC1918 proxy (such as `cloudflared`).

---

## Proxy & Protocol Mitigations

1. **HLS Segment Proxy Allowlist (`handleStreamHLSSegment`):**
   - `target` parameters are validated against `^/?(?:api/)?hls/[A-Za-z0-9_.-]+\.(?:m3u8|mp4|m4s|ts)$` with only an optional `id` query parameter, blocking access to internal `go2rtc` admin routes such as `/api/streams` (which contain decrypted RTSP/Tuya credentials).
2. **`go2rtc` Stream URI Sanitization (`media.ValidateStreamURI`):**
   - Custom `mainStreamUri` / `subStreamUri` inputs allow only camera streaming schemes (`rtsp`, `rtsps`, `dvrip`, `onvif`, `http`, `https`, `rtmp`, `rtmps`, `tuya`, `bubble`, `isapi`, `tapo`) and block whitespace, newlines, and `#` source modifiers (preventing `exec:` / `ffmpeg:` command injection).
3. **ONVIF `XAddr` SSRF Guard:**
   - `onvif.Client.ResolveServices` only accepts `Media` and `PTZ` `XAddr` URLs whose `http`/`https` hostname matches the configured camera host.
4. **Private CIDR Discovery Enforcement:**
   - `discovery.expandCIDR` restricts network scans to private RFC1918 IPv4 ranges (`<= /22` / 1024 hosts).
5. **Authorization Checks:**
   - Per-camera permission checks (`CheckUserCameraPermission`) govern video streams, snapshots, PTZ commands, and presets. Non-admin users only see NVRs linked to cameras they are authorized to view.

---

## Production Hardening Checklist

- [ ] Set a 32+ byte random `APP_SECRET` (`openssl rand -hex 32`) in `.env`.
- [ ] Use a unique strong `POSTGRES_PASSWORD`.
- [ ] Keep `COOKIE_SECURE=auto` (or `true` when using Cloudflare Tunnel exclusively).
- [ ] Enable **TOTP 2FA** on all administrator accounts.
- [ ] Restrict public exposure strictly via **Cloudflare Tunnel** (`cloudflared`) — optionally layer **Cloudflare Access** (OTP/SSO) in front of the domain.
- [ ] Rotate `APP_SECRET` only with planned re-entry of camera/cloud secrets (since `password_enc` depends on `APP_SECRET`).
