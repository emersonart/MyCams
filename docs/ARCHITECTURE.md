# MyCams Architecture

**Language / Idioma:** 🇺🇸 **English** | [🇧🇷 Português (Brasil)](pt-BR/ARCHITECTURE.md)

## High-Level Design

MyCams decouples the **Control Plane / Security / UI** (Go 1.24 + PostgreSQL + React PWA + Flutter Mobile) from the **Media Data Plane** (`go2rtc`), delivering:
1. Minimal RAM and CPU usage on low-power homelab hardware (ZimaOS, SBCs, mini-PCs).
2. Complete network isolation: `go2rtc` and local cameras/NVRs are never exposed directly to the internet.
3. Seamless remote access behind CGNAT using a single `cloudflared` HTTP/WebSocket tunnel with zero VPN clients.

```mermaid
flowchart LR
    Web["React PWA (Browser)"] -->|"HTTPS + WSS :443"| CF["Cloudflare Edge"]
    Mobile["Flutter App (Android / iOS)"] -->|"HTTPS (Bearer + MP4/HLS)"| CF
    CF -->|"Reverse Tunnel"| CFD["cloudflared"]
    CFD -->|"HTTP / WS :8080"| App["MyCams Control Plane (Go)"]

    App --> PG[("PostgreSQL 16")]
    App -->|"Authenticated Media Proxy"| Go2RTC["go2rtc (Internal Docker Net)"]

    App -->|"DVRIP TCP 34567 / ONVIF SOAP"| LocalCams["Local Cameras & NVRs"]
    Go2RTC -->|"dvrip / rtsp / onvif"| LocalCams
    Go2RTC -->|"tuya:// Cloud"| Tuya["Tuya / Smart Life Cameras"]
    Edge["Remote Edge Agent"] -.->|"WireGuard / Tunnel"| Go2RTC
```

---

## Streaming Transport Strategy

| Client | Primary Transport | Fallback | Rationale |
| :--- | :--- | :--- | :--- |
| **Desktop / Android Browsers** | **MSE (fMP4 over WebSocket `wss://`)** | **HLS (`/hls`)** | Works over standard port `443` behind `cloudflared` without UDP/ICE/CGNAT failures (~0.5–1.5s latency). |
| **iOS Safari** | **HLS (`/hls`)** | **Snapshot refresh** | Native HLS support when `MediaSource` is unavailable. |
| **Flutter Mobile App** | **Progressive MP4 (`/mp4`)** | **HLS (`/hls`) + `sub` stream** | Native Android ExoPlayer / iOS AVPlayer support over standard HTTP/HTTPS with `Authorization: Bearer`. |

Streams run **on demand (lazy)** in `go2rtc`: a camera RTSP/DVRIP session starts only when an authenticated client opens the stream and stops shortly after disconnecting. If a camera outputs H.265/HEVC and the browser rejects HEVC MSE codecs, `go2rtc` automatically activates its `ffmpeg:<slug>#video=h264` fallback source only when requested.

---

## Protocol Drivers

1. **DVRIP / NetIP / Sofia (`backend/internal/drivers/dvrip/`):**
   - 20-byte little-endian binary frame header (`0xFF` magic) + JSON payload terminated by `\n\x00`.
   - `SofiaHash` double-MD5 base-62 authentication.
   - Multi-channel NVR discovery & channel probing (`nvr.go`), plus `OPPTZControl` (`DirectionUp/Down/Left/Right`, `ZoomTile/ZoomWide`, `SetPreset`, `GotoPreset`).
2. **ONVIF (`backend/internal/drivers/onvif/`):**
   - UDP multicast WS-Discovery (`239.255.255.250:3702`).
   - SOAP 1.2 client with WS-Security `UsernameToken` + `PasswordDigest` (`SHA-1(nonce + created + password)`).
   - `GetCapabilities` (with same-host `XAddr` guard), `GetProfiles`, `GetStreamUri`, `ContinuousMove`, `Stop`, `SetPreset`, `GotoPreset`.
3. **LAN Discovery (`backend/internal/drivers/discovery/`):**
   - Runs DVRIP UDP broadcast (`34569`), ONVIF WS-Discovery (`3702`), local interface enumeration, gateway pre-probing (for Docker bridge NAT), and concurrent TCP port probing (`34567`, `554`, `80`, `5000`, `8000`, `8899`) across private RFC1918 subnets.

---

## Persistence (`PostgreSQL 16`)

Migrations live in `backend/internal/db/migrations/`:
- `001_init.sql`: `users`, `locations`, `cameras`, `camera_presets`, `user_camera_permissions`, `layouts`, `cloud_accounts`, `audit_logs`.
- `002_nvrs.sql`: `nvrs` table + `cameras.nvr_id` foreign key and H/V video & PTZ inversion capabilities.
