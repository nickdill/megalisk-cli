#!/usr/bin/env bash
set -e

BINARY="mega"
INSTALL_DIR="$HOME/.local/bin"

GREEN='\033[0;32m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
NC='\033[0m'

info()  { echo -e "${GREEN}[megalisk]${NC} $*"; }
warn()  { echo -e "${YELLOW}[megalisk]${NC} $*"; }
error() { echo -e "${RED}[megalisk]${NC} $*" >&2; exit 1; }

command -v go >/dev/null 2>&1 || error "go not found. Install Go from https://go.dev/dl/"

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

info "Building $BINARY from source..."
go build -o "$SCRIPT_DIR/$BINARY" "$SCRIPT_DIR"

mkdir -p "$INSTALL_DIR"
mv "$SCRIPT_DIR/$BINARY" "$INSTALL_DIR/$BINARY"
chmod +x "$INSTALL_DIR/$BINARY"

ensure_path() {
  local file="$1"
  [ -f "$file" ] || return 0
  grep -q "$INSTALL_DIR" "$file" 2>/dev/null && return 0
  printf '\nexport PATH="$PATH:%s"\n' "$INSTALL_DIR" >> "$file"
  echo "$file"
}

if [[ ":$PATH:" != *":$INSTALL_DIR:"* ]]; then
  warn "$INSTALL_DIR is not in your PATH — adding it now..."
  modified=()
  for rc in "$HOME/.zshrc" "$HOME/.bashrc" "$HOME/.profile"; do
    result=$(ensure_path "$rc")
    [ -n "$result" ] && modified+=("$result")
  done

  if [ ${#modified[@]} -gt 0 ]; then
    warn "Updated: ${modified[*]}"
    warn "Run one of the following to use $BINARY immediately:"
    for f in "${modified[@]}"; do
      warn "  source $f"
    done
    warn "Or open a new terminal."
  fi
else
  info "$INSTALL_DIR is already in your PATH."
fi

info "$BINARY installed to $INSTALL_DIR/$BINARY"
info "Run '$BINARY --help' to get started."
