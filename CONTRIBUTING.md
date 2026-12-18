# Contributing to MyCams

**Language / Idioma:** 🇺🇸 **English** | [🇧🇷 Português (Brasil)](CONTRIBUTING.pt-BR.md)

Thank you for your interest in contributing to **MyCams**! Whether you are fixing a bug, adding support for a new camera/NVR protocol, improving the React PWA or Flutter app, or translating documentation, this guide walks you through everything step by step.

---

## 1. Branching Model (Gitflow)

We follow a clean **Gitflow** workflow. Please read [docs/GITFLOW.md](docs/GITFLOW.md) for the full diagram and release cycle.

| Branch | Purpose | PR Target |
| :--- | :--- | :--- |
| `main` | Stable production releases tagged `vX.Y.Z` | Maintainer releases (`release/*`, `hotfix/*`) only |
| `develop` | Main integration branch for upcoming releases | **Target all community PRs here** |
| `feature/<topic>` | New features (cameras, protocols, UI, mobile) | `develop` |
| `fix/<topic>` | Non-urgent bug fixes | `develop` |
| `security/<topic>` | Security hardening & vulnerability patches | `develop` (or `main` if hotfix) |
| `docs/<topic>` | Documentation, translations, guides | `develop` |

---

## 2. Step-by-Step: How to Open a Pull Request (PR)

### Step 1: Fork & Clone

1. Click **Fork** at the top-right corner of [emersonart/MyCams](https://github.com/emersonart/MyCams).
2. Clone your fork and add `upstream`:
   ```bash
   git clone https://github.com/<YOUR-USERNAME>/MyCams.git
   cd MyCams
   git remote add upstream https://github.com/emersonart/MyCams.git
   ```

### Step 2: Sync `develop` and Create Your Branch

Always branch from the latest `develop` branch — **never directly from `main`** (except maintainers during `hotfix/*`):

```bash
git checkout develop
git pull upstream develop
git checkout -b feature/my-awesome-feature
```

### Step 3: Make Your Changes & Follow Conventional Commits

Write clear, small commits using [Conventional Commits](https://www.conventionalcommits.org/):
- `feat(backend): add ISAPI PTZ support`
- `fix(frontend): prevent layout shift in 3x3 mosaic`
- `fix(mobile): handle 2FA keyboard submit`
- `security(api): restrict HLS segment query params`
- `docs: update Cloudflare Access guide`
- `test(dvrip): add multi-channel NVR probe fixture`

### Step 4: Run Local Verification Before Pushing

Run checks for every component you touched:

- **Backend (Go 1.24+):**
  ```bash
  cd backend
  go vet ./...
  go test -race -v ./...
  ```
  *(Or with Docker if Go isn't installed locally:)*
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
  *(Or via Docker: `./mobile/build-apk.sh`)*

### Step 5: Push & Open the Pull Request

```bash
git push -u origin feature/my-awesome-feature
```

Then open GitHub (or use GitHub CLI `gh`):
```bash
gh pr create --base develop --head <YOUR-USERNAME>:feature/my-awesome-feature
```

Make sure:
1. Base branch is **`develop`**.
2. All items in `.github/PULL_REQUEST_TEMPLATE.md` are checked.
3. Any UI changes include screenshots using **synthetic/dummy camera data only** (never personal footage, `.env` keys, or real public domains).
4. Wait for `.github/workflows/ci.yml` (`Backend`, `Frontend`, `Mobile`) to pass green.

---

## 3. Coding & Security Standards

- **Zero secrets in Git:** Never commit `.env`, API tokens, `APP_SECRET`, real IPs from private environments, or APK binaries.
- **Authorization:** Every new `/api` endpoint must enforce authentication (`RequireAuth`) and per-camera/admin authorization (`CheckUserCameraPermission` / `RequireAdmin`).
- **Media Isolation:** Do not expose `go2rtc` ports directly; keep media streaming behind authenticated Go proxy handlers and validate any URI passed to `go2rtc` with `media.ValidateStreamURI`.
- **UI Consistency:** Keep `Control Room Dark` palette and `tabular-nums` typography (`Inter` + `JetBrains Mono`).

---

## 4. Reporting Security Issues

Do **not** open a public issue or PR for sensitive vulnerabilities. See [SECURITY.md](SECURITY.md).
