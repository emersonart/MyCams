# MyCams Edge Agent (Pré-pronto para Câmeras Externas)

Use esta pasta quando quiser conectar **câmeras iCSee / Intelbras / Yoosee de outra casa** (ex.: casa da mãe) direto no seu MyCams principal do ZimaOS — sem anúncios e sem depender da nuvem chinesa.

## O que você precisa na casa remota
- Qualquer plaquinha barata ou TV Box antiga rodando Linux/Armbian com Docker (~30 MB RAM usados).

## Como ativar no futuro
1. Copie `go2rtc.example.yaml` para `go2rtc.yaml` e coloque os IPs locais das câmeras daquela casa.
2. Crie um túnel no Cloudflare Zero Trust com `EDGE_TUNNEL_TOKEN` expondo `http://127.0.0.1:1984` atrás de **Cloudflare Access (Service Token)**.
3. Suba na casa remota:
   ```bash
   docker compose up -d
   ```
4. No seu MyCams principal (ZimaOS), cadastre o local remoto e adicione as câmeras apontando para o endereço do Edge Agent.
