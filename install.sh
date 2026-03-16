#!/usr/bin/env bash
set -e

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
SERVER_DIR="$SCRIPT_DIR/server"
EXT_DIR="$SCRIPT_DIR/extension"
BINARY="$EXT_DIR/mcp-server"

# ── Check dependencies ──────────────────────────────────────────────────────
if ! command -v go &>/dev/null; then
  echo "❌ Go is not installed. Please install Go 1.21+ from https://go.dev/dl/"
  exit 1
fi

if ! command -v gemini &>/dev/null; then
  echo "❌ Gemini CLI is not installed. Please install it first:"
  echo "   npm install -g @google/gemini-cli"
  exit 1
fi

# ── Build MCP server ────────────────────────────────────────────────────────
echo "🔨 Building MCP server..."
(cd "$SERVER_DIR" && go mod tidy && go build -o "$BINARY" ./cmd/main.go)
chmod +x "$BINARY"
echo "✅ MCP server built: $BINARY"

# ── Link extension ───────────────────────────────────────────────────────────
echo "🔗 Linking Gemini extension..."
# Unlink first in case it was previously linked (idempotent)
gemini extensions unlink generic-data 2>/dev/null || true
gemini extensions link "$EXT_DIR"
echo "✅ Extension linked."

echo ""
echo "🚀 Done! Run 'gemini' to start."
echo "   The 'generic-data' MCP tools will be available automatically."
