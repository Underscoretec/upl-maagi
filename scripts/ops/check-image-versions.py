#!/usr/bin/env python3
"""Compare the container images the repo uses with what Docker Hub publishes.

Reads every `FROM` in docker/**/Dockerfile* and every `image:` in
docker-compose*.yml, then prints, per image: the tag in use, the newest tag in
the same line (same major.minor, or the same major for single-number tags) and
the newest release overall. Images that aren't on Docker Hub (ghcr.io, env
substitutions) are listed as skipped.

Usage: python3 scripts/ops/check-image-versions.py [repo_root]
Only the standard library is used; it needs outbound HTTPS to hub.docker.com.
"""
import glob
import json
import os
import re
import sys
import urllib.request

ROOT = sys.argv[1] if len(sys.argv) > 1 else os.getcwd()
VERSION = re.compile(r"^(v?)(\d+)(?:\.(\d+))?(?:\.(\d+))?(-[a-z0-9.]+)?$")


def collect_images():
    found = {}
    for path in glob.glob(os.path.join(ROOT, "docker", "**", "Dockerfile*"), recursive=True):
        for line in open(path, encoding="utf-8"):
            m = re.match(r"^FROM\s+(\S+)", line)
            if m:
                found.setdefault(m.group(1), set()).add(os.path.relpath(path, ROOT))
    for path in glob.glob(os.path.join(ROOT, "docker-compose*.yml")):
        for line in open(path, encoding="utf-8"):
            m = re.match(r"^\s*image:\s*['\"]?([^'\"\s#]+)", line)
            if m:
                found.setdefault(m.group(1), set()).add(os.path.relpath(path, ROOT))
    return found


def split_ref(ref):
    ref = ref.removeprefix("docker.io/")
    if "${" in ref or ref.startswith(("ghcr.io/", "localhost/")):
        return None, None
    name, _, tag = ref.partition(":")
    if "/" not in name:
        name = "library/" + name
    return name, tag or "latest"


def hub_tags(repo, limit_pages=10):
    url = f"https://hub.docker.com/v2/repositories/{repo}/tags?page_size=100&ordering=last_updated"
    tags = []
    for _ in range(limit_pages):
        with urllib.request.urlopen(url, timeout=20) as resp:
            data = json.load(resp)
        tags += [t["name"] for t in data["results"]]
        url = data.get("next")
        if not url:
            break
    return tags


def parse(tag):
    m = VERSION.match(tag)
    if not m:
        return None
    prefix, major, minor, patch, suffix = m.groups()
    return prefix, int(major), minor, patch, suffix or ""


def key(p):
    return (p[1], int(p[2] or 0), int(p[3] or 0))


def main():
    images = collect_images()
    print(f"{'image':42} {'in use':22} {'newest in line':24} {'newest overall':20} used in")
    for ref in sorted(images):
        repo, tag = split_ref(ref)
        where = ", ".join(sorted(images[ref]))
        if repo is None:
            print(f"{ref:42} {'(skipped: not on Docker Hub)':68} {where}")
            continue
        cur = parse(tag)
        try:
            tags = hub_tags(repo)
        except Exception as exc:  # network or unknown repository
            print(f"{repo:42} {tag:22} lookup failed: {exc}")
            continue
        # Same tag shape as the one in use (prefix, suffix and number of parts).
        shaped = []
        for t in tags:
            p = parse(t)
            if not p or not cur or p[0] != cur[0] or p[4] != cur[4]:
                continue
            shaped.append((p, t))
        full = [(p, t) for p, t in shaped if p[2] is not None and p[3] is not None] or shaped
        newest = max(full, key=lambda x: key(x[0]))[1] if full else "-"
        if cur:
            same_line = [(p, t) for p, t in full
                         if p[1] == cur[1] and (cur[2] is None or p[2] == cur[2])]
            in_line = max(same_line, key=lambda x: key(x[0]))[1] if same_line else tag
        else:
            in_line = "-"
        print(f"{repo.removeprefix('library/'):42} {tag:22} {in_line:24} {newest:20} {where}")


if __name__ == "__main__":
    main()
