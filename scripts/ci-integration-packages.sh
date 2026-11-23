#!/usr/bin/env bash
# ci-integration-packages.sh — print the integration package set to run for a PR,
# scoped to the modules the PR actually changed.
#
# Rationale: the full integration suite is ~10 min. A PR that only touches one
# module's code cannot change another module's runtime behaviour, so we run only
# the changed module(s)' integration packages. ANY change outside a single
# module's tree (shared infra, cmd, go.mod, workflows, migrations, grpc, …) falls
# back to the FULL suite — the safe default.
#
# Usage:
#   scripts/ci-integration-packages.sh <base-ref>
# Prints the space-separated package list to run (empty = the changed modules have
# no integration packages → nothing to run). CI passes the result to
# `make test-integration PKGS="..."`.
#
# The canonical package list comes from `make print-integration-packages`, so
# there is one source of truth (the Makefile). Written to run on bash 3.2 (macOS)
# and bash 5 (CI): uses sed/grep, not BASH_REMATCH.
set -euo pipefail

base="${1:-origin/main}"
root="$(cd "$(dirname "$0")/.." && pwd)"
cd "$root"

# Always diff against the MERGE BASE (three-dot), which is exactly the PR's own
# changes regardless of how far `main` has advanced or whether HEAD is a PR merge
# commit. (An earlier two-dot fallback wrongly pulled in files from commits merged
# to main after the PR branched → the whole suite ran on a 1-file PR.) With
# fetch-depth:0 the merge base always resolves; fail closed (full suite) if not.
mb="$(git merge-base "$base" HEAD 2>/dev/null || true)"
if [ -z "$mb" ]; then
	# Cannot determine the base → run everything (safe default).
	make -s print-integration-packages | tr '\n' ' '
	echo
	exit 0
fi
changed="$(git diff --name-only "$mb" HEAD)"

full="$(make -s print-integration-packages)"

# A change is "module-local" iff it lives under internal/modules/<mod>/ or under
# internal/shared/integration_tests/<mod>/ (the per-module testbeds). Anything
# else is broad → full suite.
mods=""
broad=0
while IFS= read -r f; do
	[ -z "$f" ] && continue
	# Integration-neutral files: cannot affect Go runtime behaviour, so they
	# neither force the full suite nor add a module. Covers the re-org ratchet
	# baselines + arch guards (they run in the UNIT lane, not integration), all
	# markdown/docs, and the workflow/script that drive scoping itself.
	case "$f" in
		internal/architecture/*|docs/*|*.md|.github/workflows/integration-tests.yml|scripts/ci-integration-packages.sh)
			continue ;;
	esac
	m="$(printf '%s\n' "$f" | sed -nE 's#^internal/modules/([a-z_]+)/.*#\1#p')"
	if [ -z "$m" ]; then
		m="$(printf '%s\n' "$f" | sed -nE 's#^internal/shared/integration_tests/([a-z_]+)/.*#\1#p')"
	fi
	if [ -z "$m" ]; then
		broad=1
		break
	fi
	mods="$mods $m"
done <<EOF
$changed
EOF

if [ "$broad" -eq 1 ]; then
	# A changed file lives outside any single module's tree → run everything.
	printf '%s ' $full
	echo
	exit 0
fi

if [ -z "$(printf '%s' "$mods" | tr -d ' ')" ]; then
	# All changed files were integration-neutral (docs / arch baselines / workflow
	# / script), or nothing changed → no module code changed → run NOTHING.
	# Empty output ⇒ CI skips the integration step. (Fix for a workflow/docs-only
	# PR wrongly triggering the full suite.)
	echo ""
	exit 0
fi

# Build one alternation (rental|owner|…) and select packages whose path has a
# /modules/<mod> or /integration_tests/<mod> segment for a changed module.
# Segment-exact ((/|$) boundary) so "owner" never matches "owner_group".
alt="$(printf '%s\n' $mods | sort -u | paste -sd'|' -)"
# grep may match nothing (module has no integration package) → || true so the
# pipeline does not trip set -e/pipefail; empty output means "run nothing".
matched="$(printf '%s\n' "$full" | grep -E "/(modules|integration_tests)/(${alt})(/|\$)" || true)"
printf '%s\n' "$matched" | tr '\n' ' ' | sed 's/  */ /g;s/^ //;s/ $//'
