#!/usr/bin/env bash
# Local dev only — invoked by `mega update` for source installs.
# Not used by production binary installs (install.sh).
set -e

BINARY="mega"
INSTALL_DIR="$HOME/.local/bin"
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

GREEN='\033[0;32m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
NC='\033[0m'

info()  { echo -e "${GREEN}[megalisk]${NC} $*"; }
warn()  { echo -e "${YELLOW}[megalisk]${NC} $*"; }
error() { echo -e "${RED}[megalisk]${NC} $*" >&2; exit 1; }

command -v go  >/dev/null 2>&1 || error "go not found. Install Go from https://go.dev/dl/"
command -v git >/dev/null 2>&1 || error "git not found."

git -C "$SCRIPT_DIR" rev-parse --git-dir >/dev/null 2>&1 || \
  error "Not a git repo — this script is for local dev installs only."

info "Pulling latest changes..."
git -C "$SCRIPT_DIR" pull

info "Building $BINARY from source..."
go build -ldflags "-X github.com/nickdill/megalisk-cli/cmd.sourceDir=$SCRIPT_DIR" -o "$SCRIPT_DIR/$BINARY" "$SCRIPT_DIR"

mkdir -p "$INSTALL_DIR"
mv "$SCRIPT_DIR/$BINARY" "$INSTALL_DIR/$BINARY"
chmod +x "$INSTALL_DIR/$BINARY"

info "$BINARY updated at $INSTALL_DIR/$BINARY"
info "Run '$BINARY --help' to get started."
