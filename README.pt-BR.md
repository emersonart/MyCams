<div align="center">

# MyCams

**Central unificada self-hosted para câmeras IP e NVRs — sem anúncios, sem nuvem obrigatória, pronta para CGNAT e Cloudflare Tunnel.**

[![CI](https://github.com/emersonart/MyCams/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/emersonart/MyCams/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-emerald.svg)](LICENSE)
[![Go](https://img.shields.io/badge/Go-1.24-00ADD8?logo=go&logoColor=white)](backend/go.mod)
[![React](https://img.shields.io/badge/React-19-61DAFB?logo=react&logoColor=black)](frontend/package.json)
[![Flutter](https://img.shields.io/badge/Flutter-Android%20%7C%20iOS-02569B?logo=flutter&logoColor=white)](mobile/pubspec.yaml)

**Idioma / Language:** [🇺🇸 English](README.md) | 🇧🇷 **Português (Brasil)**

</div>

---

## Visão Geral

O **MyCams** centraliza câmeras IP e NVRs de múltiplos ecossistemas (**iCSee / XMEye, Intelbras, Hikvision, Yoosee, ONVIF, RTSP e Nova Digital / Tuya / Smart Life**) em um servidor leve (**Go + PostgreSQL + `go2rtc` + React PWA**) acompanhado de um **aplicativo nativo em Flutter** (Android e iOS).

Projetado para rodar em servidor local / homelab (como **ZimaOS**, Raspberry Pi ou qualquer host Docker) **atrás de CGNAT**, sem abrir portas no roteador e sem precisar instalar VPN no celular — bastando apontar um túnel **Cloudflare (`cloudflared`)** para uma única porta HTTP.

---

## Capturas de Tela (Interface Real)

### Mosaico Ao Vivo (`1x1` / `2x2` / `3x3` em SD + HD Automático em Foco)
![Mosaico Ao Vivo MyCams](docs/screenshots/live-view.png)

### Visualização em Foco, Controle PTZ, Presets e Inversão H/V
![Controle PTZ MyCams](docs/screenshots/ptz-control.png)

### Gestão Centralizada de NVRs e Importação Automática de Canais
![NVRs MyCams](docs/screenshots/nvrs.png)

### Busca Automática na Rede Local (DVRIP Broadcast + ONVIF WS-Discovery + Varredura TCP)
![Descoberta de Rede MyCams](docs/screenshots/discovery.png)

### Conta, 2FA (TOTP), Permissões por Câmera e Logs de Auditoria
![Segurança e Configurações MyCams](docs/screenshots/settings.png)

### Autenticação
![Login MyCams](docs/screenshots/login.png)

---

## Recursos Principais

- **Drivers Multi-Protocolo:**
  - **DVRIP / NetIP (TCP `34567`):** Protocolo binário nativo de câmeras e NVRs **iCSee / Xiongmai** com `SofiaHash`, leitura de informações do aparelho, PTZ contínuo ao segurar, Zoom e Presets.
  - **ONVIF (SOAP + WS-Security):** `GetCapabilities`, `GetProfiles`, `GetStreamUri`, `ContinuousMove`, `Stop`, `SetPreset`, `GotoPreset` e WS-Discovery multicast (`3702`).
  - **RTSP e Lente Dupla:** Sub-stream (`SD`) no mosaico para economizar banda + stream principal (`HD`) ao abrir em foco, além de recorte para câmeras de lente dupla (Superior / Inferior).
  - **Nova Digital / Smart Life / Tuya:** Integração externa via `go2rtc` (`tuya://`) com credenciais cifradas em **AES-256-GCM**.
- **Gateway de Mídia Isolado (`go2rtc`):**
  - Streams iniciam **sob demanda (lazy)** apenas quando um usuário autenticado abre a câmera, via proxy `/api/cameras/{id}/ws` (MSE/fMP4), `/mp4`, `/hls` ou `/snapshot`.
  - Fallback automático on-demand para H.264 (`ffmpeg:<stream>#video=h264`) para câmeras H.265/HEVC em navegadores sem suporte nativo.
- **Descoberta Automática Inteligente:**
  - Combina broadcast DVRIP (`UDP 34569`), ONVIF WS-Discovery (`UDP 3702`), detecção de interfaces locais e sondagem de gateways residenciais mesmo dentro de container Docker bridge (com override opcional `LAN_SUBNET`).
- **Segurança Completa:**
  - Hash de senhas em **Argon2id**, criptografia **AES-256-GCM** para senhas de câmeras/NVRs/nuvem, **2FA via TOTP**, **JWT HS256** (`HttpOnly` cookie no navegador + `Authorization: Bearer` no app mobile), validação do usuário em banco a cada requisição, *rate limit* em login, controle granular de acesso (`admin` / `viewer`) e registro de auditoria.
- **Aplicativo Nativo Flutter (`mobile/`):**
  - Funciona tanto na rede local (`http://...`) quanto via **Cloudflare Tunnel** (`https://...`), com armazenamento seguro (`FlutterSecureStorage`), login com **2FA**, grade ao vivo, canais de NVRs, player nativo MP4/HLS, controles PTZ contínuos, presets, inversão H/V e tela cheia horizontal.

---

## Matriz de Compatibilidade

| Marca / Ecossistema | Vídeo | PTZ e Presets | Busca Automática | Observações |
| :--- | :---: | :---: | :---: | :--- |
| **iCSee / XMEye (Câmeras e NVRs)** | `dvrip://` + fallback RTSP | DVRIP (`34567`) | UDP `34569` + TCP `34567` | Importa múltiplos canais de NVR automaticamente |
| **Intelbras / Hikvision** | `rtsp://` / `onvif://` | ONVIF SOAP | WS-Discovery `3702` + TCP `80`/`554` | Autenticação `UsernameToken` Digest |
| **Yoosee / Câmeras IP Genéricas** | `rtsp://` | ONVIF (porta `5000`/`8899`) | WS-Discovery + varredura TCP | Classifica automaticamente portas `5000` e `8899` |
| **Nova Digital / Smart Life (Tuya)** | `tuya://` via `go2rtc` | — | Cadastro manual (`Device ID`) | Via Tuya OpenAPI ou credenciais Smart App |

---

## Arquitetura

```mermaid
flowchart LR
    Client["React PWA / App Flutter Nativo"] -->|"HTTPS + WSS :443"| CF["Cloudflare Edge"]
    CF -->|"Túnel Reverso"| CFD["cloudflared"]
    CFD -->|"HTTP / WS :8080"| App["MyCams Control Plane (Go)"]

    App --> PG[("PostgreSQL 16")]
    App -->|"Proxy de Mídia Autenticado"| Go2RTC["go2rtc (Rede Interna Docker)"]

    App -->|"DVRIP / ONVIF SOAP"| LocalCams["Câmeras Locais e NVRs"]
    Go2RTC -->|"dvrip / rtsp / onvif"| LocalCams
    Go2RTC -->|"tuya:// Cloud"| CloudCams["Câmeras Tuya / Smart Life"]
```

Detalhes completos em [docs/pt-BR/ARCHITECTURE.md](docs/pt-BR/ARCHITECTURE.md) e [docs/pt-BR/SECURITY.md](docs/pt-BR/SECURITY.md).

---

## Subindo no ZimaOS / Docker + Cloudflare Tunnel (CGNAT)

### 1. Configurar o `.env`

```bash
git clone https://github.com/emersonart/MyCams.git
cd MyCams
cp .env.example .env
```

Edite o `.env` e defina valores seguros:
- `POSTGRES_PASSWORD`: senha forte para o PostgreSQL
- `APP_SECRET`: chave secreta aleatória com 32+ caracteres (`openssl rand -hex 32`)
- `MYCAMS_PORT`: porta HTTP no host (padrão `8080`, ou `8580` se a `8080` estiver ocupada)
- `COOKIE_SECURE=auto`: ativa cookies `Secure` automaticamente quando acessado via HTTPS (`cloudflared`), mantendo HTTP liberado na LAN local

### 2. Iniciar os containers

```bash
docker compose up -d --build
```

Verifique os serviços:
```bash
docker compose ps
```

> **Opcional — Broadcast UDP nativo no Linux / ZimaOS:**
> Para habilitar descoberta via UDP multicast (`3702`) e DVRIP broadcast (`34569`) diretamente na LAN mantendo Postgres e `go2rtc` restritos a `127.0.0.1`:
> ```bash
> docker compose -f docker-compose.yml -f docker-compose.lan.yml up -d --build
> ```

### 3. Expor via Cloudflare Tunnel (`cloudflared`)

1. No painel **Cloudflare Zero Trust → Networks → Tunnels**, selecione seu túnel.
2. Adicione um **Public Hostname** (ex.: `cams.seudominio.com.br`):
   - **Service Type:** `HTTP`
   - **URL:** `http://<IP-DO-ZIMAOS>:8080` *(ou `http://mycams-app:8080` se `cloudflared` estiver na mesma rede Docker)*
3. Em **Network** no painel DNS da Cloudflare, mantenha **WebSockets** ativado.
4. *(Recomendado)* Ative **2FA (TOTP)** na aba **Conta** do MyCams.

### 4. Primeiro Acesso

Acesse `https://cams.seudominio.com.br` (ou `http://<IP-DO-ZIMAOS>:8080` na rede local) para criar o usuário administrador inicial e vá em **Descobrir Rede** ou **NVRs** para importar suas câmeras.

---

## Aplicativo Nativo Flutter (Android / iOS)

Compile o APK instalável para Android usando Docker (sem precisar instalar Flutter ou Android SDK na máquina):

```bash
./mobile/build-apk.sh
```

O APK será gerado em: `mobile/build/app/outputs/flutter-apk/app-release.apk`

Para iOS (requer macOS + Xcode):
```bash
cd mobile && flutter pub get && flutter build ios
```

Veja também [mobile/README.md](mobile/README.md).

---

## Como Contribuir (Gitflow & Pull Requests)

Contribuições são muito bem-vindas! Este repositório segue **Gitflow**:
- `main`: versões estáveis em produção com tag `vX.Y.Z`
- `develop`: branch principal de integração para todos os PRs
- `feature/*`, `fix/*`, `docs/*`, `security/*`: branches criadas a partir de `develop`

Leia o tutorial passo a passo de como criar um fork, branches, commits, testes e abrir seu Pull Request:
- 🇧🇷 [Guia de Contribuição (CONTRIBUTING.pt-BR.md)](CONTRIBUTING.pt-BR.md) e [Guia Gitflow (docs/pt-BR/GITFLOW.md)](docs/pt-BR/GITFLOW.md)
- 🇺🇸 [Contributing Guide (CONTRIBUTING.md)](CONTRIBUTING.md) e [Gitflow Guide (docs/GITFLOW.md)](docs/GITFLOW.md)

---

## Licença

Distribuído sob a licença [MIT](LICENSE).
