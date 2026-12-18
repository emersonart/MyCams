# Arquitetura de Segurança e Endurecimento

**Idioma / Language:** [🇺🇸 English](../SECURITY.md) | 🇧🇷 **Português (Brasil)**

## Fronteiras de Confiança

O MyCams isola a **borda exposta** (navegadores, app Flutter, Cloudflare Tunnel) das **redes internas de controle e mídia**:

1. **Entrada HTTP (`mycams-app:8080`):**
   - HTTPS terminado no `cloudflared` (ou acesso HTTP local na LAN).
   - Todas as rotas `/api` (exceto `/api/health`, `/api/auth/setup-status`, `/api/auth/setup` e `/api/auth/login`) exigem JWT válido em `RequireAuth`.
   - Rotas administrativas (cadastro de câmeras, NVRs, descoberta LAN, contas cloud, usuários e logs) exigem adicionalmente `RequireAdmin`.
   - Respostas HTTP incluem cabeçalhos defensivos (`X-Content-Type-Options: nosniff`, `X-Frame-Options: DENY`, `Referrer-Policy: no-referrer`, `Permissions-Policy` e `Content-Security-Policy`).
2. **Plano Interno (`go2rtc:1984`, `postgres:5432`):**
   - Acessível apenas na rede interna Docker `mycams-net` (ou `127.0.0.1` no modo `docker-compose.lan.yml`).
   - Nunca exposto diretamente para navegadores ou celular.

---

## Criptografia e Autenticação

| Dado / Credencial | Mecanismo | Detalhes |
| :--- | :--- | :--- |
| **Senhas de usuários** | **Argon2id** | `m=65536` (64 MiB), `t=3`, `p=2`, salt aleatório de 16 bytes (`internal/auth/password.go`) |
| **Senhas de câmeras, NVRs, nuvem e 2FA** | **AES-256-GCM** | Envelope `enc:v1:` com chave de 256 bits derivada via `SHA-256(APP_SECRET)` (`internal/crypto/cipher.go`) |
| **Tokens de sessão** | **JWT HS256** | Validade de 7 dias (`internal/auth/jwt.go`), cookie `HttpOnly` + `SameSite=Lax` + `Secure` automático no Web, `Authorization: Bearer` no app mobile |
| **2FA** | **TOTP (RFC 6238)** | Códigos de 6 dígitos SHA-1 com janela de ±1 passo (`internal/auth/totp.go`) |

### Proteções de Sessão e Setup
- `RequireAuth` verifica a assinatura do JWT e consulta o usuário no banco a cada requisição, garantindo que contas removidas ou administradores rebaixados percam acesso imediatamente.
- O setup inicial (`POST /api/auth/setup`) utiliza lock exclusivo (`setupMu`) para impedir condições de corrida na criação do primeiro administrador.
- O login aplica *rate limit* tanto por IP confiável (`ip:<endereço>`) quanto por nome de usuário (`user:<username>`). Os cabeçalhos `CF-Connecting-IP` e `X-Forwarded-For` só são aceitos quando o peer TCP direto é loopback ou rede privada RFC1918 (como o `cloudflared`).

---

## Mitigações em Proxies e Protocolos

1. **Allowlist no Proxy de Segmentos HLS (`handleStreamHLSSegment`):**
   - O parâmetro `target` aceita exclusivamente caminhos `^/?(?:api/)?hls/[A-Za-z0-9_.-]+\.(?:m3u8|mp4|m4s|ts)$` com no máximo o parâmetro `id`, bloqueando acesso a rotas administrativas internas do `go2rtc` (como `/api/streams`).
2. **Sanitização de URIs do `go2rtc` (`media.ValidateStreamURI`):**
   - `mainStreamUri` e `subStreamUri` aceitam apenas protocolos de câmera permitidos (`rtsp`, `rtsps`, `dvrip`, `onvif`, `http`, `https`, `rtmp`, `rtmps`, `tuya`, `bubble`, `isapi`, `tapo`) e bloqueiam espaços, quebras de linha e modificadores `#` (prevenindo injeção de comandos `exec:`/`ffmpeg:`).
3. **Proteção contra SSRF no ONVIF (`XAddr`):**
   - `onvif.Client.ResolveServices` só aceita URLs `http`/`https` retornadas pelo dispositivo se o hostname for idêntico ao IP/host da câmera configurada.
4. **Varredura Restrita a Redes Privadas (RFC1918):**
   - `discovery.expandCIDR` bloqueia qualquer faixa IP pública e limita o scan a sub-redes privadas de até 1024 hosts (`/22`).
5. **Autorização por Câmera e NVR:**
   - Visualização de streams, snapshots, PTZ e presets validam `CheckUserCameraPermission`. Usuários não-admin veem apenas NVRs que contêm câmeras autorizadas.

---

## Checklist para Produção

- [ ] Definir `APP_SECRET` forte com 32+ bytes aleatórios (`openssl rand -hex 32`) no `.env`.
- [ ] Definir `POSTGRES_PASSWORD` única e forte.
- [ ] Manter `COOKIE_SECURE=auto` (ou `true` se usar exclusivamente HTTPS via Cloudflare Tunnel).
- [ ] Ativar **2FA (TOTP)** nas contas de administrador.
- [ ] Expor o serviço apenas pelo **Cloudflare Tunnel** (`cloudflared`) sem *port forwarding* no roteador.
