#!/usr/bin/env bash
set -e

BIN="$HOME/.local/bin/mega"

[ -f "$BIN" ] || { echo "[megalisk] mega not found at $BIN"; exit 1; }
rm "$BIN"
echo "[megalisk] Uninstalled mega from $BIN"
