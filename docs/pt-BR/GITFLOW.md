# Guia do Fluxo Gitflow

**Idioma / Language:** [🇺🇸 English](../GITFLOW.md) | 🇧🇷 **Português (Brasil)**

O **MyCams** adota o modelo **Gitflow** para manter a branch `main` sempre estável e pronta para deploy, enquanto novas entregas são integradas na `develop`.

```mermaid
gitGraph
   commit id: "v1.0.0" tag: "v1.0.0"
   branch develop
   checkout develop
   branch feature/audio-onvif
   checkout feature/audio-onvif
   commit id: "feat: audio bidirecional"
   checkout develop
   merge feature/audio-onvif id: "PR #12 -> develop"
   branch release/1.1.0
   checkout release/1.1.0
   commit id: "chore: prepara v1.1.0"
   checkout main
   merge release/1.1.0 tag: "v1.1.0"
   checkout develop
   merge release/1.1.0 id: "back-merge release"
```

---

## Papel de Cada Branch

1. **`main`** (Produção / Releases)
   - Contém apenas versões estáveis e tagueadas (`vX.Y.Z`).
   - Não recebe commits diretos de funcionalidades.
2. **`develop`** (Integração Contínua)
   - Concentra todas as funcionalidades concluídas e correções aguardando o próximo lançamento.
   - **Todos os Pull Requests de contribuidores devem apontar para `develop`.**
3. **Branches Auxiliares:**
   - `feature/<nome>` — criada a partir da `develop`, integrada de volta na `develop` via PR.
   - `fix/<nome>` — correção de bug comum criada a partir da `develop`, integrada na `develop` via PR.
   - `release/<versao>` — criada a partir da `develop` para estabilizar uma nova versão (ajuste de `CHANGELOG.md`, QA) e mergeada em `main` (com tag) e de volta em `develop`.
   - `hotfix/<nome>` — correção emergencial criada a partir da `main` e mergeada tanto em `main` (nova tag de patch) quanto em `develop`.

---

## Comandos do Dia a Dia

### Iniciar uma Feature ou Fix
```bash
git checkout develop
git pull origin develop
git checkout -b feature/minha-alteracao
```

### Finalizar e Abrir Pull Request
```bash
git push -u origin feature/minha-alteracao
gh pr create --base develop
```

### Publicar uma Nova Versão (Mantenedores)
```bash
git checkout develop
git pull origin develop
git checkout -b release/1.1.0

# Atualize o CHANGELOG.md e valide os testes, então:
git commit -am "chore(release): prepare v1.1.0"

git checkout main
git merge --no-ff release/1.1.0
git tag -a v1.1.0 -m "Release v1.1.0"
git push origin main --tags

git checkout develop
git merge --no-ff release/1.1.0
git push origin develop
git branch -d release/1.1.0
```

### Hotfix Urgente em Produção (Mantenedores)
```bash
git checkout main
git pull origin main
git checkout -b hotfix/correcao-critica
# Aplique a correção + testes + commit
git checkout main
git merge --no-ff hotfix/correcao-critica
git tag -a v1.0.1 -m "Hotfix v1.0.1"
git push origin main --tags

git checkout develop
git merge --no-ff hotfix/correcao-critica
git push origin develop
git branch -d hotfix/correcao-critica
```
