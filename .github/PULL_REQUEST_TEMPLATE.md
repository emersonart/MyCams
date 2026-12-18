## Summary / Resumo

<!-- Describe what this PR changes and why. Link related issue(s), e.g., Closes #12 -->

## Type of Change / Tipo de Alteração

- [ ] `feat:` New feature (non-breaking)
- [ ] `fix:` Bug fix (non-breaking)
- [ ] `security:` Security hardening or vulnerability fix
- [ ] `docs:` Documentation only (EN / PT-BR)
- [ ] `refactor:` Code restructuring without changing behavior
- [ ] `test:` Adding or updating tests
- [ ] `chore:` Build, CI, dependencies, or tooling

## Gitflow Checklist

- [ ] Branch created from **`develop`** (or **`main`** only for urgent `hotfix/*` — target base PR branch is **`develop`**)
- [ ] Commits follow **Conventional Commits** (`feat(backend): ...`, `fix(frontend): ...`)
- [ ] No secrets, `.env`, `.apk`, `node_modules`, or personal LAN IPs/captures committed

## Verification / Verificação

- [ ] **Backend Go:** `go vet ./...` and `go test -race ./...` passed
- [ ] **Frontend React:** `npx tsc --noEmit` and `npm run build` passed
- [ ] **Mobile Flutter (if touched):** `flutter analyze` and `flutter test` passed
- [ ] **Security check:** Input validation, authorization checks, and secret handling reviewed

## Screenshots (if UI changed) / Capturas de Tela

<!-- Paste before/after screenshots using dummy/synthetic data only -->
