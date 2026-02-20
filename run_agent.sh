#!/bin/bash

BASE_DIR="$(cd "$(dirname "$0")" && pwd)"
SERVER_DIR="$BASE_DIR/server"
EXT_DIR="$BASE_DIR/extension"

echo "🤖 Initializing MemoryArchitect (Stdio Edition)..."

# 1. Build the Go server
echo "🔨 Building Go server..."
cd "$SERVER_DIR"
# Ensure dependencies are tidy
go mod tidy
# Build for local platform
go build -o server cmd/main.go
if [ $? -ne 0 ]; then
    echo "❌ Server build failed."
    exit 1
fi
echo "✅ Server built successfully at $SERVER_DIR/server."

# 2. Build the Extension
echo "🔨 Building Extension..."
cd "$EXT_DIR"
npm install --silent
npm run build --silent
if [ $? -ne 0 ]; then
    echo "❌ Extension build failed."
    exit 1
fi
echo "✅ Extension built successfully."

# 3. Synchronize Extension with CLI
echo "🔄 Synchronizing extension..."
rm -rf /home/zhenya/.gemini/extensions/rag-memory/*
cp -r "$EXT_DIR"/* /home/zhenya/.gemini/extensions/rag-memory/
echo "✅ Extension copied to /home/zhenya/.gemini/extensions/rag-memory/."

# 4. Clean up old memory server registration (it was using SSE)
gemini mcp remove memory-server --quiet > /dev/null 2>&1 || true
gemini mcp remove memory --quiet > /dev/null 2>&1 || true

# 5. Add memory server with stdio
echo "➕ Registering stdio memory server..."
gemini mcp add memory --command "$SERVER_DIR/server"

echo "🚀 Launching Gemini CLI with MemoryArchitect..."

# Use the installed extension and prompt to activate the skill
export MEMORY_SERVER_PATH="$SERVER_DIR/server"
gemini \
  --extensions "$EXT_DIR/dist/index.js" \
  --prompt-interactive "System: Use skill 'memory-architect-skill'. Recover past rules with 'query_memory' and confirm your connection to the stdio database."
