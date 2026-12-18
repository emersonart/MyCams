# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [1.0.0] - 2026-12-18

### Added
- **Go Control Plane (`backend/`):**
  - Multi-protocol camera drivers: DVRIP/NetIP (Xiongmai/iCSee binary frame + `SofiaHash` + PTZ + presets), ONVIF SOAP/WS-Security (ContinuousMove/Stop/Presets + WS-Discovery), RTSP, and Tuya/Smart Life (`go2rtc` cloud source generation).
  - Centralized NVR management (`nvrs`, `probe`, `sync-channels`) for iCSee DVRIP and ONVIF NVRs.
  - Automatic LAN discovery (`dvrip-broadcast` UDP 34569 + ONVIF WS-Discovery UDP 3702 + concurrent TCP subnet scanner with Docker gateway fallback).
  - Streaming proxy (`/api/cameras/{id}/ws`, `/hls`, `/hls-segment`, `/mp4`, `/snapshot`) keeping `go2rtc` isolated on the internal Docker network.
  - Security foundation: Argon2id user passwords, AES-256-GCM camera/cloud secret encryption, HS256 JWT (`HttpOnly` cookie + `Authorization: Bearer`), TOTP 2FA, login rate limiting, per-camera RBAC permissions (`viewer` / `admin`), and audit logs.
- **React PWA Frontend (`frontend/`):**
  - Live `1x1`, `2x2`, and `3x3` mosaic in SD with automatic HD focus view, saved grid layouts, fullscreen, snapshots, dual-lens video crop (Top / Bottom), and H/V video & PTZ inversion toggles.
  - NVR dashboard, LAN discovery wizard, Cloud integration manager, and account/2FA/permission management UI.
- **Native Flutter Mobile App (`mobile/`):**
  - MVVM Android & iOS client supporting local LAN HTTP and remote HTTPS (Cloudflare Tunnel), `FlutterSecureStorage`, TOTP 2FA login, NVR channel navigation, native MP4/HLS streaming, `WakelockPlus`, landscape fullscreen, dual-lens crop, PTZ hold controls, presets, and H/V inversion.
- **Deployment & Open-Source Governance:**
  - Multi-stage Alpine Docker build (`docker/Dockerfile`), standard bridge `docker-compose.yml` (CGNAT/`cloudflared` ready), optional Linux host-network override (`docker-compose.lan.yml`), and remote `edge-agent/` compose scaffold.
  - GitHub Actions CI (`backend`, `frontend`, `mobile`), Gitflow guide, bilingual EN/PT-BR documentation, and issue/PR templates.

### Security
- Restricted `/api/cameras/{id}/hls-segment` target parameter strictly to validated HLS playlist/segment paths without arbitrary query parameters.
- Added `ValidateStreamURI` scheme and `#` modifier allowlist on camera stream URIs to prevent `go2rtc` `exec:`/`ffmpeg:` command injection.
- Enforced camera-level authorization checks on preset listing (`GET /api/cameras/{id}/presets`) and filtered NVR listing/details (`GET /api/nvrs`, `GET /api/nvrs/{id}`) for non-admin users.
- Restricted `CF-Connecting-IP` / `X-Forwarded-For` trust strictly to loopback/private proxy peers, added username-scoped login rate limiting, synchronized initial admin setup (`setupMu`), added HTTP security headers (`CSP`, `X-Frame-Options`, `nosniff`), and enforced live DB user/role checks in `RequireAuth`.
- Enforced same-host `XAddr` validation on ONVIF `GetCapabilities` and restricted CIDR scanning strictly to private RFC1918 IPv4 subnets.
