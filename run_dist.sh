#!/bin/bash
# Configuration
BASE_DIR="$(cd "$(dirname "$0")" && pwd)"
IMAGE_NAME="memory-architect-server"

# Ensure memory.json exists locally to mount it for persistence
touch "$BASE_DIR/server/memory.json"

echo "🔄 Starting MemoryArchitect containers via Docker Compose..."
cd "$BASE_DIR/server"
docker compose up -d --build

# Set path for the extension to find the server
export MEMORY_SERVER_PATH="http://localhost:8080/sse"

echo "🚀 Launching Gemini CLI with Dockerized MemoryArchitect (SSE)..."

cd "$BASE_DIR"
gemini \
  --extensions "$BASE_DIR/extension/dist/index.js" \
  --prompt-interactive "System: Use skill 'memory-architect-skill'. All memories are stored in Docker via SSE. Confirm your readiness."
