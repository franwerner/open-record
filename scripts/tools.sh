#!/usr/bin/env bash
# Installs the pinned Go dev tools scripts/check.sh runs into .tools/bin,
# built with the Go on PATH. Nothing is installed for the user: .tools/ is
# inside the repository and ignored by git. Re-running is a no-op once the
# pinned versions are there; bump a version here and the next run rebuilds it.
set -euo pipefail
HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO="$(cd "$HERE/.." && pwd)"
BIN="$REPO/.tools/bin"

# name, module path, version. Each version must build with the Go version in
# go.mod (1.26): a linter built with an older Go cannot load newer code.
TOOLS=(
  "golangci-lint github.com/golangci/golangci-lint/v2/cmd/golangci-lint v2.15.0"
  "govulncheck golang.org/x/vuln/cmd/govulncheck v1.10.0"
)

mkdir -p "$BIN"
for entry in "${TOOLS[@]}"; do
  read -r name module version <<<"$entry"
  stamp="$BIN/.$name.version"
  if [ -x "$BIN/$name" ] && [ "$(cat "$stamp" 2>/dev/null)" = "$version" ]; then
    continue
  fi
  echo "==> installing $name $version into .tools/bin"
  GOBIN="$BIN" GOTOOLCHAIN=local go install "$module@$version"
  echo "$version" >"$stamp"
done
