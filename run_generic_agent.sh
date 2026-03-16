#!/bin/bash
set -e

BASE_DIR="$(cd "$(dirname "$0")" && pwd)"
SERVER_DIR="$BASE_DIR/server"
EXT_DIR="$BASE_DIR/extension"

echo "🤖 Initializing Generic Data MCP Agent Flow..."

# 1. Build the Go server
echo "🔨 Building Go generic MCP server..."
cd "$SERVER_DIR"
go mod tidy
go build -o mcp-server cmd/main.go
echo "✅ Server built successfully at $SERVER_DIR/mcp-server."

# 2. Build the Extension
echo "🔨 Building TS Extension..."
cd "$EXT_DIR"
npm install --silent
npm run build --silent
echo "✅ Extension built successfully."

# 3. Clean up the old extensions and synchronize
echo "🔄 Synchronizing extension with Gemini CLI..."
EXT_DEST="$HOME/.gemini/extensions/generic-data-extension"
mkdir -p "$EXT_DEST"
rm -rf "$EXT_DEST/*"
cp -r "$EXT_DIR"/* "$EXT_DEST/"
echo "✅ Extension synchronized."

# 4. Remove old stdio memory servers
echo "🧹 Cleaning up old MCP connections..."
gemini mcp remove memory-server --quiet > /dev/null 2>&1 || true
gemini mcp remove memory --quiet > /dev/null 2>&1 || true
gemini mcp remove generic-data --quiet > /dev/null 2>&1 || true

# 5. Add new generic-data server with stdio
echo "➕ Registering generic-data stdio server..."
gemini mcp add generic-data --command "$SERVER_DIR/mcp-server" --args="-transport=stdio"

echo "🚀 Launching Gemini CLI..."

export MEMORY_SERVER_PATH="$SERVER_DIR/mcp-server"
gemini \
  --extensions "$EXT_DIR/dist/index.js" \
  --prompt-interactive "System: Use skill 'generic-data-skill'. Begin by querying global knowledge with 'query_data' and confirming your connection."
