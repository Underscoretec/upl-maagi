# Runbook — Purge large committed binaries from git history

**Status:** Done 2026-11-16. `main` was rewritten with `--strip-blobs-bigger-than 5M` and force-pushed (tree unchanged; every commit hash changed). A fresh clone's `.git` went from about 210 MB to 85 MB, and the GH001 warning is gone. Staging, integration tests and image builds passed on the new history. Kept for reference if another purge is ever needed.
**Owner:** (assign) · **Coordinated with:** all committers (force-push + re-clone required).

## Why

Compiled build artifacts were committed and still live in git **history**, bloating the repo
(~163 MiB on a fresh clone) and triggering GitHub's large-file warning on every push:

```
remote: warning: File 0295dded… is 88.42 MB; this is larger than GitHub's recommended maximum file size of 50.00 MB
remote: warning: GH001: Large files detected.
```

Removing them from HEAD (done — the `/api` server binary and `cmd/encrypt-data/encrypt-data` are now
untracked + gitignored, PRs #893 and the root `/api` rule) stops **new** accumulation but does **not**
shrink history or clear the warning. Only a history rewrite does.

## Offending blobs

Re-verified 2026-11-16: the pack was 202 MiB. Every blob over 5 MB in history is a build output or an image that is no longer in `main` (the largest file in `main` is 3.2 MB):

| Path | Size |
|------|------|
| `api` | 88.42 MB, plus four older builds of about 23 MB |
| `cmd/encrypt-data/encrypt-data` | 24.34 MB |
| `build/maggi` | 19.35 MB |
| `encrypt-documents` | 13.20 MB |
| `frontend/maagi-ui-final/public/login.jpg` | 14.54 MB (removed from `main`) |
| `frontend/maagi-ui-final/public/apartment.jpg` | 5.67 MB (removed from `main`) |

Earlier list (2026-09-14):

| Path | Size | Notes |
|------|------|-------|
| `api` | 88.42 MB | compiled Go server binary; introduced in `c387cd365 "feat: add payment interfaces"`. Blob `0295ddedb2ffd22e10cda28b38ba85ba144e7b69`. |
| `api` (older builds) | ~23 MB ×3 | earlier commits of the same root binary. |
| `cmd/encrypt-data/encrypt-data` | 24.34 MB | compiled Mach-O arm64; untracked at HEAD by #893, still in history. |

Re-verify the current list before running:

```bash
# largest blobs across all history, with paths
git rev-list --objects --all \
  | git cat-file --batch-check='%(objecttype) %(objectname) %(objectsize) %(rest)' \
  | awk '/^blob/ {print $3, $4}' | sort -rn | head -20 \
  | awk '{printf "%.2f MB\t%s\n", $1/1048576, $2}'
```

## Preconditions

- **Secrets in history are rotated first.** A rewrite does not un-leak anything: anyone with a clone keeps the old commits. Scan with `gitleaks git --log-opts="origin/main" --redact .` and rotate every real credential found, before the purge. The 2026-11-16 scan (4,657 commits) found, besides expired demo tokens in docs: staging's Garage S3 key and Garage `rpc_secret` (rotated; the `rpc_secret` moved out of `docker/garage/garage.toml` into the `GARAGE_RPC_SECRET` secret). The `ENCRYPTION_MASTER_KEY` in docs was never used: staging and production used Vault at the time (staging has since moved to a key set by its deploy).

- **Freeze merges to `main`** for the maintenance window; announce to all committers.
- Install `git-filter-repo` (preferred over `filter-branch`): `brew install git-filter-repo` (or `pip install git-filter-repo`). BFG is an acceptable alternative.
- Ensure every open PR branch is either merged or noted — **they will need to be rebased/re-created** after the rewrite (their old SHAs disappear).
- Confirm you can force-push protected `main` (temporarily relax branch protection, or have an admin do it).

## Procedure (git-filter-repo)

Run against a **fresh mirror clone** — filter-repo refuses to run on a working repo with a remote, and a mirror keeps the original untouched as a backup.

```bash
# 1. Fresh mirror (this is the backup — do not delete until verified)
git clone --mirror git@github.com:ethoscloud/maagi.git maagi-purge.git
cd maagi-purge.git

# 1b. Drop GitHub's read-only pull-request refs from the mirror: GitHub refuses
#     pushes to refs/pull/*, which makes `git push --mirror` fail.
git for-each-ref --format='%(refname)' refs/pull | xargs -n 1 git update-ref -d

# 2. Strip the artifact paths from ALL history (choose ONE approach)
#    (a) by explicit path — precise, removes these files everywhere:
git filter-repo --invert-paths \
  --path api \
  --path cmd/encrypt-data/encrypt-data
#    (b) OR by size — recommended: catches every binary listed above. Nothing
#        in main is over 5 MB, so no current file is touched:
# git filter-repo --strip-blobs-bigger-than 5M

# 3. Sanity-check size + that the blobs are gone
git rev-list --objects --all \
  | git cat-file --batch-check='%(objecttype) %(objectname) %(objectsize) %(rest)' \
  | awk '/^blob/ {print $3, $4}' | sort -rn | head -5 \
  | awk '{printf "%.2f MB\t%s\n", $1/1048576, $2}'
du -sh .   # expect a large drop (~150 MB)

# 4. filter-repo removes the origin remote by design — re-add and force-push.
#    GitHub holds only main (no other branches or tags as of 2026-11-16), so push
#    main explicitly:
git remote add origin git@github.com:ethoscloud/maagi.git
git push --force origin main
```

> `--mirror` force-pushes every branch and tag with the rewritten history. If branch protection blocks
> it, relax protection on `main` for the window, or push `main` explicitly:
> `git push --force origin main`.

## After the rewrite — every committer

Fresh clones are small at once. GitHub's own repository size does not drop: the
old commits stay reachable from closed pull requests until GitHub Support runs a
garbage collection. Ask for it only if a secret must disappear from GitHub.

**Keep your untracked files.** `.env`, `.env.local` and import CSVs are not in git:
a new clone does not have them. Copy them from the old clone before deleting it:

```bash
cd old-clone && git ls-files --others --ignored --exclude-standard \
  | grep -vE '(^|/)(node_modules|tmp|dist|bin)(/|$)' > /tmp/keep.txt
rsync -a --files-from=/tmp/keep.txt ./ ../new-clone/
```

Old local clones now have divergent history. Simplest is a **fresh clone**. To keep an existing clone:

```bash
git fetch origin
git checkout main && git reset --hard origin/main
# for a feature branch, recreate it off the new main and cherry-pick your work:
#   git checkout -b my-branch origin/main && git cherry-pick <your-old-shas>
```

Do **not** `git merge` or `git pull` old branches into the rewritten history — it reintroduces the
purged blobs.

## Verification

- A fresh `git clone` is ~150 MB smaller.
- `git push` of a new branch no longer emits the `GH001 … 88.42 MB` warning.
- The size-check command in step 3 shows no blob over ~25 MB (or your chosen threshold).

## Rollback

The `maagi-purge.git` mirror from step 1 is the pre-rewrite backup. If anything is wrong before you
force-push, discard the mirror and start over. **After** the force-push, rollback means force-pushing
the backup mirror back — coordinate immediately if needed.

## Prevention (already in place)

- `.gitignore`: `/api` (root server binary) and `cmd/encrypt-data/encrypt-data` are ignored (#893).
- If adding new `cmd/<x>/` binaries, gitignore `cmd/<x>/<x>` (the compiled output has no extension, so
  it isn't caught by a generic pattern). Consider a pre-commit check that rejects staged files over,
  say, 20 MB.
