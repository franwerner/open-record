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
# go.mod: golangci-lint v1.61.0 and govulncheck v1.1.3 are the last ones that
# build with Go 1.22.
TOOLS=(
  "golangci-lint github.com/golangci/golangci-lint/cmd/golangci-lint v1.61.0"
  "govulncheck golang.org/x/vuln/cmd/govulncheck v1.1.3"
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
