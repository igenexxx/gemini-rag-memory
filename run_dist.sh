#!/bin/bash
# Configuration
BASE_DIR="$(cd "$(dirname "$0")" && pwd)"
IMAGE_NAME="memory-architect-server"
CONFIG_FILE=".memory-env"

# Ensure memory.json exists locally to mount it for persistence
touch "$BASE_DIR/server/memory.json"

# Set path for the extension to find the "server" command
# We use docker run as the "binary"
export MEMORY_SERVER_PATH="docker run -i --rm --env-file $BASE_DIR/$CONFIG_FILE -v $BASE_DIR/server/memory.json:/root/memory.json $IMAGE_NAME"

echo "🚀 Launching Gemini CLI with Dockerized MemoryArchitect..."

gemini 
  --extensions "$BASE_DIR/extension/dist/index.js" 
  --prompt-interactive "System: Use skill 'memory-architect-skill'. All memories are stored in Docker. Confirm your readiness."
