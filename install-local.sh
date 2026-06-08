#!/usr/bin/env bash
set -e

BINARY="mega"
INSTALL_DIR="$HOME/.local/bin"
GO_MIN=22        # minimum Go 1.x minor version required
GO_VERSION="1.22.5"  # version to fetch if Go is absent or too old

GREEN='\033[0;32m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
NC='\033[0m'

info()  { echo -e "${GREEN}[megalisk]${NC} $*"; }
warn()  { echo -e "${YELLOW}[megalisk]${NC} $*"; }
error() { echo -e "${RED}[megalisk]${NC} $*" >&2; exit 1; }

ensure_go() {
  if command -v go >/dev/null 2>&1; then
    local minor
    minor=$(go version | grep -oE 'go1\.([0-9]+)' | grep -oE '[0-9]+$')
    if [ -n "$minor" ] && [ "$minor" -ge "$GO_MIN" ]; then
      return 0
    fi
    warn "Go is installed but version is too old (need ≥1.$GO_MIN). Installing a newer version..."
  else
    warn "Go not found. Installing automatically..."
  fi

  local os arch
  os=$(uname -s | tr '[:upper:]' '[:lower:]')
  arch=$(uname -m)
  case "$arch" in
    x86_64)        arch="amd64" ;;
    arm64|aarch64) arch="arm64" ;;
    *) error "Unsupported architecture: $arch" ;;
  esac

  if [[ "$os" == "darwin" ]] && command -v brew >/dev/null 2>&1; then
    info "Installing Go via Homebrew..."
    brew install go
  else
    local url="https://go.dev/dl/go${GO_VERSION}.${os}-${arch}.tar.gz"
    mkdir -p "$HOME/.local"
    info "Downloading Go $GO_VERSION from go.dev..."
    curl -fsSL "$url" | tar -xz -C "$HOME/.local"
    export PATH="$HOME/.local/go/bin:$PATH"
    info "Go $GO_VERSION installed at $HOME/.local/go"
  fi

  command -v go >/dev/null 2>&1 || error "Go installation failed. Install manually: https://go.dev/dl/"
}

ensure_go

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

info "Building $BINARY from source..."
go build -ldflags "-X github.com/nickdill/megalisk-cli/cmd.sourceDir=$SCRIPT_DIR" -o "$SCRIPT_DIR/$BINARY" "$SCRIPT_DIR"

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
