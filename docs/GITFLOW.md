# Gitflow Workflow Guide

**Language / Idioma:** 🇺🇸 **English** | [🇧🇷 Português (Brasil)](docs/pt-BR/GITFLOW.md)

MyCams uses **Gitflow** to keep `main` always deployable while allowing parallel feature development on `develop`.

```mermaid
gitGraph
   commit id: "v1.0.0" tag: "v1.0.0"
   branch develop
   checkout develop
   branch feature/onvif-audio
   checkout feature/onvif-audio
   commit id: "feat: audio backchannel"
   checkout develop
   merge feature/onvif-audio id: "PR #12 -> develop"
   branch release/1.1.0
   checkout release/1.1.0
   commit id: "chore: bump v1.1.0"
   checkout main
   merge release/1.1.0 tag: "v1.1.0"
   checkout develop
   merge release/1.1.0 id: "back-merge release"
```

---

## Branch Roles

1. **`main`** (Protected production branch)
   - Every commit on `main` represents a tested, release-ready version tagged `vX.Y.Z`.
   - Direct feature commits to `main` are forbidden.
2. **`develop`** (Integration branch)
   - Holds completed features and bug fixes awaiting the next release.
   - All community Pull Requests target `develop`.
3. **Supporting Branches:**
   - `feature/<slug>` — branched from `develop`, merged back to `develop` via PR.
   - `fix/<slug>` — non-urgent bug fix branched from `develop`, merged back to `develop` via PR.
   - `release/<version>` — branched from `develop` when preparing `vX.Y.Z` (changelog + version bump + QA), then merged into both `main` (tagged) and `develop`.
   - `hotfix/<slug>` — urgent production/security fix branched from `main`, merged into **both** `main` (patch tag) and `develop`.

---

## Common Commands

### Starting a Feature or Fix
```bash
git checkout develop
git pull origin develop
git checkout -b feature/my-change
```

### Finishing via Pull Request
```bash
git push -u origin feature/my-change
gh pr create --base develop
```

### Preparing a Release (Maintainers)
```bash
git checkout develop
git pull origin develop
git checkout -b release/1.1.0

# Update CHANGELOG.md and version tags, then:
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

### Emergency Hotfix (Maintainers)
```bash
git checkout main
git pull origin main
git checkout -b hotfix/cve-patch
# Fix + tests + commit
git checkout main
git merge --no-ff hotfix/cve-patch
git tag -a v1.0.1 -m "Hotfix v1.0.1"
git push origin main --tags

git checkout develop
git merge --no-ff hotfix/cve-patch
git push origin develop
git branch -d hotfix/cve-patch
```
