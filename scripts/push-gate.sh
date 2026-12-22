#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

echo "==> [1/6] Checking git branch (must be main)"
BRANCH="$(git rev-parse --abbrev-ref HEAD)"
if [[ "$BRANCH" != "main" ]]; then
  echo "FAIL: Current branch is '$BRANCH'. Direct work on 'main' is required (no feature branches or PRs)." >&2
  exit 1
fi

echo "==> [2/6] Checking for Cyrillic characters (0 allowed)"
if command -v python3 >/dev/null 2>&1; then
  python3 - <<'PY'
import os, re, subprocess, sys

pattern = re.compile(r"[\u0400-\u04FF]")
out = subprocess.check_output(["git", "ls-files", "--cached", "--others", "--exclude-standard"], text=True)
bad = []
for path in out.splitlines():
    if not path or not os.path.isfile(path):
        continue
    try:
        data = open(path, "rb").read()
        text = data.decode("utf-8")
    except Exception:
        continue
    for lineno, line in enumerate(text.splitlines(), 1):
        if pattern.search(line):
            bad.append(f"{path}:{lineno}: {line.strip()[:120]}")
if bad:
    print("FAIL: Cyrillic characters found:", file=sys.stderr)
    for item in bad[:20]:
        print("  " + item, file=sys.stderr)
    sys.exit(1)
print("OK: 0 Cyrillic matches across repository files.")
PY
else
  echo "FAIL: python3 is required for Cyrillic audit." >&2
  exit 1
fi

echo "==> [3/6] Checking gofmt"
UNFORMATTED="$(gofmt -l .)"
if [[ -n "$UNFORMATTED" ]]; then
  echo "FAIL: Unformatted Go files:" >&2
  echo "$UNFORMATTED" >&2
  exit 1
fi
echo "OK: gofmt clean."

echo "==> [4/6] Running go vet ./..."
go vet ./...

echo "==> [5/6] Running go test -race -count=1 ./..."
go test -race -count=1 ./...

echo "==> [6/6] Building ./cmd/buildy-server"
mkdir -p bin
go build -o bin/buildy-server ./cmd/buildy-server
rm -f bin/buildy-server

echo "PASS: All push-gate checks succeeded."
