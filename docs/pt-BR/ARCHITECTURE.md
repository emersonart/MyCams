# Arquitetura do MyCams

**Idioma / Language:** [🇺🇸 English](../ARCHITECTURE.md) | 🇧🇷 **Português (Brasil)**

## Visão Geral

O MyCams separa **Control Plane / Segurança / UI** (Go 1.24 + PostgreSQL + React PWA + App Flutter) do **Data Plane de Mídia** (`go2rtc`), garantindo:
1. Baixo consumo de RAM e CPU em servidores locais (ZimaOS, SBCs, mini-PCs).
2. Nenhuma porta do `go2rtc`, PostgreSQL ou das câmeras exposta diretamente na internet.
3. Compatibilidade nativa com CGNAT + `cloudflared` sem precisar de VPN no celular.

```mermaid
flowchart LR
    Web["React PWA (Navegador)"] -->|"HTTPS + WSS :443"| CF["Cloudflare Edge"]
    Mobile["App Flutter (Android / iOS)"] -->|"HTTPS (Bearer + MP4/HLS)"| CF
    CF -->|"Túnel Reverso"| CFD["cloudflared (ZimaOS)"]
    CFD -->|"HTTP / WS :8080"| App["MyCams Control Plane (Go)"]

    App --> PG[("PostgreSQL 16")]
    App -->|"Proxy de Mídia Autenticado"| Go2RTC["go2rtc (Rede Interna Docker)"]

    App -->|"DVRIP TCP 34567 / ONVIF SOAP"| LocalCams["Câmeras Locais e NVRs"]
    Go2RTC -->|"dvrip / rtsp / onvif"| LocalCams
    Go2RTC -->|"tuya:// Cloud API"| TuyaCam["Câmeras Tuya / Smart Life"]
    Edge["Edge Agent Remoto"] -.->|"WireGuard / Túnel"| Go2RTC
```

---

## Estratégia de Transporte de Vídeo

| Cliente | Transporte Principal | Fallback | Motivo |
| :--- | :--- | :--- | :--- |
| **Navegadores Desktop / Android** | **MSE (fMP4 sobre `wss://`)** | **HLS (`/hls`)** | Trafega na porta padrão `443` via `cloudflared` sem exigir portas UDP/ICE (~0,5–1,5s de latência). |
| **iOS Safari** | **HLS (`/hls`)** | **Snapshot** | Reprodução nativa quando `MediaSource` não está disponível. |
| **App Nativo Flutter** | **MP4 Progressivo (`/mp4`)** | **HLS (`/hls`) + `sub`** | Compatível com ExoPlayer (Android) e AVPlayer (iOS) autenticando via `Authorization: Bearer`. |

O `go2rtc` opera **sob demanda (lazy)**: a sessão com a câmera só abre quando um cliente autenticado inicia o stream e fecha automaticamente após a desconexão. Para câmeras H.265/HEVC em navegadores sem suporte MSE nativo, o fallback `ffmpeg:<slug>#video=h264` só transcodifica quando necessário.

---

## Drivers de Protocolo e Descoberta

1. **DVRIP / NetIP / Sofia (`backend/internal/drivers/dvrip/`):**
   - Frame binário de 20 bytes little-endian (`0xFF` magic) + payload JSON terminado em `\n\x00`.
   - Autenticação `SofiaHash` (MD5 dobrado em 8 caracteres base-62).
   - Sondagem de múltiplos canais em NVRs (`nvr.go`) e controle PTZ (`OPPTZControl`: direção contínua, parada, zoom e presets).
2. **ONVIF (`backend/internal/drivers/onvif/`):**
   - Descoberta multicast UDP (`239.255.255.250:3702`).
   - Cliente SOAP 1.2 com WS-Security `UsernameToken` + `PasswordDigest` (`SHA-1(nonce + created + password)`).
   - `GetCapabilities` (com trava anti-SSRF de mesmo host), `GetProfiles`, `GetStreamUri`, `ContinuousMove`, `Stop`, `SetPreset`, `GotoPreset`.
3. **Scanner LAN (`backend/internal/drivers/discovery/`):**
   - Combina DVRIP UDP broadcast (`34569`), WS-Discovery (`3702`), detecção de interfaces locais, pre-probe de gateways residenciais (atrás da bridge Docker) e varredura TCP concorrente nas portas `34567`, `554`, `80`, `5000`, `8000`, `8899` em faixas RFC1918.

---

## Persistência (`PostgreSQL 16`)

As migrações ficam em `backend/internal/db/migrations/`:
- `001_init.sql`: `users`, `locations`, `cameras`, `camera_presets`, `user_camera_permissions`, `layouts`, `cloud_accounts`, `audit_logs`.
- `002_nvrs.sql`: tabela `nvrs`, vínculo `cameras.nvr_id` e flags de inversão H/V de vídeo e PTZ.
