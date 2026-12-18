# Contribuindo com o MyCams

**Idioma / Language:** [🇺🇸 English](CONTRIBUTING.md) | 🇧🇷 **Português (Brasil)**

Obrigado pelo interesse em contribuir com o **MyCams**! Seja corrigindo um bug, adicionando suporte a um novo protocolo de câmera/NVR, melhorando a interface React, o app Flutter ou a documentação, este guia mostra o passo a passo completo para abrir um Pull Request (PR).

---

## 1. Modelo de Branches (Gitflow)

Utilizamos o fluxo **Gitflow**. Veja o diagrama completo e os comandos em [docs/pt-BR/GITFLOW.md](docs/pt-BR/GITFLOW.md).

| Branch | Finalidade | Destino do PR |
| :--- | :--- | :--- |
| `main` | Versões estáveis de produção com tags `vX.Y.Z` | Apenas releases (`release/*`, `hotfix/*`) |
| `develop` | Branch de integração contínua para próximas versões | **Envie todos os PRs para cá** |
| `feature/<assunto>` | Novas funcionalidades | `develop` |
| `fix/<assunto>` | Correções de bugs não emergenciais | `develop` |
| `security/<assunto>` | Correções ou endurecimento de segurança | `develop` (ou `main` se for *hotfix*) |
| `docs/<assunto>` | Documentação, traduções e guias | `develop` |

---

## 2. Tutorial Passo a Passo: Como Abrir um Pull Request (PR)

### Passo 1: Faça um Fork e Clone o Repositório

1. Clique em **Fork** no canto superior direito de [emersonart/MyCams](https://github.com/emersonart/MyCams).
2. Clone o seu fork e configure o repositório original como `upstream`:
   ```bash
   git clone https://github.com/<SEU-USUARIO>/MyCams.git
   cd MyCams
   git remote add upstream https://github.com/emersonart/MyCams.git
   ```

### Passo 2: Atualize a `develop` e Crie Sua Branch

Sempre crie sua branch a partir da `develop` atualizada — **nunca direto da `main`** (exceto em `hotfix/*` emergencial de manutenção):

```bash
git checkout develop
git pull upstream develop
git checkout -b feature/minha-nova-funcionalidade
```

### Passo 3: Implemente e Faça Commits Padronizados (Conventional Commits)

Escreva commits claros e objetivos seguindo o padrão [Conventional Commits](https://www.conventionalcommits.org/):
- `feat(backend): adiciona suporte a PTZ via ISAPI`
- `fix(frontend): corrige redimensionamento no mosaico 3x3`
- `fix(mobile): melhora fallback HLS no player nativo`
- `security(api): restringe parâmetros de segmento HLS`
- `docs: atualiza guia do Cloudflare Tunnel`
- `test(dvrip): adiciona testes de leitura de canais do NVR`

### Passo 4: Execute os Testes Locais Antes do Push

Rode as verificações correspondentes às partes alteradas:

- **Backend (Go 1.24+):**
  ```bash
  cd backend
  go vet ./...
  go test -race -v ./...
  ```
  *(Ou usando Docker se não tiver Go instalado:)*
  ```bash
  docker run --rm -v "$PWD/backend:/src" -w /src golang:1.24-alpine sh -c "go vet ./... && go test -v ./..."
  ```

- **Frontend (React 19 + TypeScript + Vite):**
  ```bash
  cd frontend
  npm ci
  npx tsc --noEmit
  npm run build
  ```

- **Mobile (Flutter):**
  ```bash
  cd mobile
  flutter pub get
  flutter analyze
  flutter test
  ```
  *(Ou via Docker: `./mobile/build-apk.sh`)*

### Passo 5: Envie a Branch e Abra o Pull Request

```bash
git push -u origin feature/minha-nova-funcionalidade
```

Em seguida abra o PR pela interface do GitHub ou pelo CLI `gh`:
```bash
gh pr create --base develop --head <SEU-USUARIO>:feature/minha-nova-funcionalidade
```

Confira antes de enviar:
1. A branch base do PR deve ser **`develop`**.
2. Preencha todos os itens do template `.github/PULL_REQUEST_TEMPLATE.md`.
3. Se houver mudanças visuais, adicione capturas de tela **apenas com dados sintéticos/fictícios** (nunca imagens reais de câmeras, IPs pessoais, `.env` ou domínios privados).
4. Aguarde todos os jobs do GitHub Actions (`.github/workflows/ci.yml`: `Backend`, `Frontend` e `Mobile`) ficarem verdes.

---

## 3. Padrões de Código e Segurança

- **Zero segredos no Git:** Nunca comite `.env`, senhas, tokens, `APP_SECRET`, binários `.apk` ou dados reais da sua rede.
- **Autorização:** Toda nova rota em `/api` precisa validar sessão (`RequireAuth`) e permissões granulares (`CheckUserCameraPermission` / `RequireAdmin`).
- **Isolamento do `go2rtc`:** Nunca exponha as portas do `go2rtc` diretamente; valide qualquer URI de stream com `media.ValidateStreamURI`.

---

## 4. Reporte de Vulnerabilidades

**Não** abra issues públicas nem PRs públicos para falhas de segurança críticas. Veja [SECURITY.md](SECURITY.md).
