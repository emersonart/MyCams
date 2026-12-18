<div align="center">

# MyCams

**Unified, self-hosted IP camera & NVR hub — no ads, no forced cloud lock-in, CGNAT & Cloudflare Tunnel ready.**

[![CI](https://github.com/emersonart/MyCams/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/emersonart/MyCams/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-emerald.svg)](LICENSE)
[![Go](https://img.shields.io/badge/Go-1.24-00ADD8?logo=go&logoColor=white)](backend/go.mod)
[![React](https://img.shields.io/badge/React-19-61DAFB?logo=react&logoColor=black)](frontend/package.json)
[![Flutter](https://img.shields.io/badge/Flutter-Android%20%7C%20iOS-02569B?logo=flutter&logoColor=white)](mobile/pubspec.yaml)

**Language / Idioma:** 🇺🇸 **English** | [🇧🇷 Português (Brasil)](README.pt-BR.md)

</div>

---

## Overview

**MyCams** centralizes cameras and NVRs from multiple ecosystems (iCSee/XMEye, Intelbras, Hikvision, Yoosee, ONVIF, RTSP, and Tuya/Smart Life) into a fast **Go + PostgreSQL + `go2rtc` + React PWA** control plane plus a **native Flutter mobile app** (Android & iOS).

Built specifically for homelabs behind **CGNAT** (such as ZimaOS, Raspberry Pi, or any Docker host), MyCams runs safely behind a single **Cloudflare Tunnel (`cloudflared`)** HTTP origin with **zero exposed camera/RTSP ports** and **no VPN required on your phone**.

---

## Screenshots

### Live Mosaic (`1x1` / `2x2` / `3x3` SD + Automatic HD Focus)
![MyCams Live Mosaic](docs/screenshots/live-view.png)

### Focus View, PTZ Controls, Presets & Video/PTZ H/V Inversion
![MyCams PTZ Controls](docs/screenshots/ptz-control.png)

### Centralized NVR Management & Auto-Channel Import
![MyCams NVR Management](docs/screenshots/nvrs.png)

### Automatic LAN Discovery (DVRIP Broadcast + ONVIF WS-Discovery + TCP Scan)
![MyCams LAN Discovery](docs/screenshots/discovery.png)

### Security, 2FA (TOTP), Per-Camera Permissions & Audit Logs
![MyCams Security Settings](docs/screenshots/settings.png)

### Authentication
![MyCams Login](docs/screenshots/login.png)

---

## Key Features

- **Multi-Protocol Drivers:**
  - **DVRIP / NetIP (TCP `34567`):** Native binary client with `SofiaHash`, device info, PTZ hold/stop, Zoom, and Presets for iCSee/XMEye cameras and NVRs.
  - **ONVIF (SOAP + WS-Security):** `GetCapabilities`, `GetProfiles`, `GetStreamUri`, `ContinuousMove`, `Stop`, `SetPreset`, `GotoPreset`, and UDP multicast WS-Discovery (`3702`).
  - **RTSP & Dual-Lens Support:** Sub-stream (`SD`) in live grid + main-stream (`HD`) in focus, with Top/Bottom crop toggle for dual-lens cameras.
  - **Tuya / Smart Life Cloud:** Bridge external smart cameras via `go2rtc` (`tuya://`) with AES-256-GCM encrypted credentials.
- **Zero-Exposure Media Gateway (`go2rtc`):**
  - Camera streams run **on-demand (lazy)** inside an internal Docker network and proxy over authenticated `/api/cameras/{id}/ws` (MSE/fMP4), `/mp4`, `/hls`, and `/snapshot`.
  - Automatic on-demand H.264 fallback (`ffmpeg:<stream>#video=h264`) for H.265/HEVC cameras in browsers without native HEVC MSE.
- **Smart Auto-Discovery:**
  - Combines DVRIP UDP broadcast (`34569`), ONVIF WS-Discovery (`3702`), local interface detection, and gateway probing behind Docker NAT (`LAN_SUBNET` override also supported).
- **Security First:**
  - **Argon2id** password hashes, **AES-256-GCM** encryption at rest for camera/NVR/cloud passwords, **TOTP 2FA**, **HS256 JWT** (`HttpOnly` cookie for web + `Bearer` token for mobile), live DB session verification, rate limiting, per-camera RBAC permissions (`admin` / `viewer`), and audit logs.
- **Native Flutter Mobile App (`mobile/`):**
  - Connects to both local LAN (`http://...`) and remote Cloudflare Tunnel (`https://...`), with `FlutterSecureStorage`, 2FA login, NVR drilldown, native MP4/HLS player, PTZ hold controls, presets, and landscape fullscreen.

---

## Protocol & Compatibility Matrix

| Brand / Ecosystem | Video Stream | PTZ & Presets | Auto Discovery | Notes |
| :--- | :---: | :---: | :---: | :--- |
| **iCSee / XMEye (Cameras & NVRs)** | `dvrip://` + Xiongmai RTSP fallback | DVRIP (`34567`) | UDP `34569` + TCP `34567` | Supports multi-channel NVRs & auto-import |
| **Intelbras / Hikvision** | `rtsp://` / `onvif://` | ONVIF SOAP | WS-Discovery `3702` + TCP `80`/`554` | Uses `UsernameToken` Digest auth |
| **Yoosee / Generic IP Cameras** | `rtsp://` | ONVIF (port `5000`/`8899`) | WS-Discovery + TCP scan | Auto-classifies ports `5000` & `8899` |
| **Nova Digital / Smart Life (Tuya)** | `tuya://` via `go2rtc` | — | Manual (`Device ID`) | Uses Tuya OpenAPI or Smart App creds |

---

## Architecture

```mermaid
flowchart LR
    Client["React PWA / Flutter Native App"] -->|"HTTPS + WSS :443"| CF["Cloudflare Edge"]
    CF -->|"Reverse Tunnel"| CFD["cloudflared"]
    CFD -->|"HTTP / WS :8080"| App["MyCams Control Plane (Go)"]

    App --> PG[("PostgreSQL 16")]
    App -->|"Authenticated Media Proxy"| Go2RTC["go2rtc (Internal Docker Net)"]

    App -->|"DVRIP / ONVIF SOAP"| LocalCams["Local Cameras & NVRs"]
    Go2RTC -->|"dvrip / rtsp / onvif"| LocalCams
    Go2RTC -->|"tuya:// Cloud"| CloudCams["Tuya / Smart Life Cameras"]
```

For full details, see [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) and [docs/SECURITY.md](docs/SECURITY.md).

---

## Quick Start (Docker + CGNAT / Cloudflare Tunnel)

### 1. Configure Environment Variables

```bash
git clone https://github.com/emersonart/MyCams.git
cd MyCams
cp .env.example .env
```

Edit `.env` and set strong values:
- `POSTGRES_PASSWORD`: strong database password
- `APP_SECRET`: random secret with at least 32 characters (`openssl rand -hex 32`)
- `MYCAMS_PORT`: host HTTP port (default `8080`, or `8580` if `8080` is taken)
- `COOKIE_SECURE=auto`: automatically uses `Secure` cookies over HTTPS (`X-Forwarded-Proto: https`) while allowing local LAN HTTP testing

### 2. Start the Stack

```bash
docker compose up -d --build
```

Verify containers:
```bash
docker compose ps
```

> **Optional — Native UDP LAN Broadcast on Linux / ZimaOS:**
> If you want raw UDP multicast (`3702`) and DVRIP broadcast (`34569`) discovery on Linux while keeping PostgreSQL and `go2rtc` bound strictly to `127.0.0.1`:
> ```bash
> docker compose -f docker-compose.yml -f docker-compose.lan.yml up -d --build
> ```

### 3. Expose via Cloudflare Tunnel (`cloudflared`)

1. Open **Cloudflare Zero Trust → Networks → Tunnels** and select your tunnel.
2. Add a **Public Hostname** (e.g., `cams.yourdomain.com`):
   - **Service Type:** `HTTP`
   - **URL:** `http://<HOST_LAN_IP>:8080` *(or `http://mycams-app:8080` if sharing the Docker network)*
3. Ensure **WebSockets** is enabled under **Network** in Cloudflare DNS/Dashboard.
4. *(Recommended)* Enable **TOTP 2FA** in MyCams **Conta (Account)** or add a Cloudflare Access policy.

### 4. First Login

Visit `https://cams.yourdomain.com` (or `http://<HOST_LAN_IP>:8080`) to create the initial **Admin** account, then open **Descobrir Rede (Discover Network)** or **NVRs** to add your devices.

---

## Native Mobile App (Flutter — Android / iOS)

Build an installable Android APK using Docker (no local Flutter/Android SDK needed):

```bash
./mobile/build-apk.sh
```

Output: `mobile/build/app/outputs/flutter-apk/app-release.apk`

For iOS (requires macOS + Xcode):
```bash
cd mobile && flutter pub get && flutter build ios
```

More details in [mobile/README.md](mobile/README.md).

---

## Contributing & Gitflow

Contributions are very welcome! This repository uses **Gitflow**:
- `main`: stable production releases (`vX.Y.Z`)
- `develop`: integration branch for all PRs
- `feature/*`, `fix/*`, `docs/*`, `security/*`: short-lived branches created from `develop`

Read the step-by-step tutorial on how to fork, branch, commit, test, and open a Pull Request:
- 🇺🇸 [Contributing Guide (CONTRIBUTING.md)](CONTRIBUTING.md) & [Gitflow Guide (docs/GITFLOW.md)](docs/GITFLOW.md)
- 🇧🇷 [Guia de Contribuição (CONTRIBUTING.pt-BR.md)](CONTRIBUTING.pt-BR.md) & [Guia Gitflow (docs/pt-BR/GITFLOW.md)](docs/pt-BR/GITFLOW.md)

---

## License

Licensed under the [MIT License](LICENSE).
