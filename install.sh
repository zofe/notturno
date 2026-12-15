#!/bin/sh
# Notturno installer: curl -fsSL https://raw.githubusercontent.com/zofe/notturno/main/install.sh | sh
# Downloads the latest release for this machine and runs "notturno install" (as root, or through sudo).
set -eu
case "$(uname -m)" in
  x86_64|amd64) arch=amd64 ;;
  aarch64|arm64) arch=arm64 ;;
  *) echo "notturno: no build for $(uname -m)" >&2; exit 1 ;;
esac
bin=$(mktemp /tmp/notturno.XXXXXX)
# a fork that publishes its own releases: NOTTURNO_REPO=owner/repo sh (the original's by default)
repo="${NOTTURNO_REPO:-zofe/notturno}"
case "$repo" in */*/*|*[!A-Za-z0-9_./-]*|*..*|/*|*/) echo "notturno: NOTTURNO_REPO must be like owner/repo" >&2; exit 1 ;; esac
case "$repo" in */*) ;; *) echo "notturno: NOTTURNO_REPO must be like owner/repo" >&2; exit 1 ;; esac
url="https://github.com/$repo/releases/latest/download/notturno_linux_$arch"
if command -v curl >/dev/null 2>&1; then curl -fsSL -o "$bin" "$url"
elif command -v wget >/dev/null 2>&1; then wget -qO "$bin" "$url"
else echo "notturno: curl or wget needed" >&2; exit 1; fi
chmod +x "$bin"
# already installed for everyone: only the binary changes, then the service restarts (no questions)
if [ -x /usr/local/bin/notturno ] && [ -f /etc/notturno/env ]; then
  run=""; [ "$(id -u)" = 0 ] || run=sudo
  $run install -m 0755 "$bin" /usr/local/bin/notturno && rm -f "$bin"
  $run systemctl restart notturno
  echo "notturno updated to $(/usr/local/bin/notturno version 2>/dev/null)"
  exit 0
fi
# the installer may ask a question: read it from the terminal, not from this pipe
if [ "$(id -u)" = 0 ]; then "$bin" install </dev/tty
elif command -v sudo >/dev/null 2>&1; then sudo "$bin" install </dev/tty
else "$bin" install </dev/tty; fi
rm -f "$bin"
