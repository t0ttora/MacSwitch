#!/bin/zsh
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT/windows"

RSRC="${RSRC:-$HOME/go/bin/rsrc}"
if [[ ! -x "$RSRC" ]]; then
    if command -v rsrc >/dev/null 2>&1; then
        RSRC="$(command -v rsrc)"
    else
        echo "rsrc bulunamadı. Kur: go install github.com/akavel/rsrc@latest" >&2
        exit 1
    fi
fi

mkdir -p "$ROOT/dist"
cp "$ROOT/assets/icon.ico" ./icon.ico
"$RSRC" -arch amd64 -manifest MacSwitch.exe.manifest -ico icon.ico -o rsrc_windows_amd64.syso

gofmt -w ./*.go
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags "-H=windowsgui -s -w" -o "$ROOT/dist/MacSwitch.exe" .
echo "Built $ROOT/dist/MacSwitch.exe"
