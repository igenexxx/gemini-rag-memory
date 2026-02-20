#!/bin/bash

# Configuration
IMAGE_NAME="memory-architect-server"
VERSION="2.2.0"
CONFIG_FILE=".memory-env"

echo "🌍 Initializing MemoryArchitect Distribution Setup..."

# 1. Prompt for necessary tokens (optional/propagated to MCP)
if [ ! -f "$CONFIG_FILE" ]; then
    echo "🔑 No environment file found. Let's set up some tokens if needed."
    read -p "Enter GITHUB_TOKEN (optional, press Enter to skip): " GH_TOKEN
    read -p "Enter any other secret (optional): " OTHER_SECRET
    
    echo "GITHUB_TOKEN=$GH_TOKEN" > "$CONFIG_FILE"
    echo "OTHER_SECRET=$OTHER_SECRET" >> "$CONFIG_FILE"
    echo "✅ Configuration saved to $CONFIG_FILE."
else
    echo "✅ Configuration file $CONFIG_FILE already exists."
fi

# 2. Build the Docker Image
echo "🐳 Building Docker image for the Memory Server..."
cd server
if ! docker build -t "$IMAGE_NAME:$VERSION" -t "$IMAGE_NAME:latest" .; then
    echo "❌ Docker build failed. Is Docker running?"
    exit 1
fi
echo "✅ Docker image '$IMAGE_NAME' built successfully."
cd ..

# 3. Build the TypeScript Extension (Local logic wrapper)
echo "🔨 Building Extension (TypeScript)..."
cd extension
npm install --silent
npm run build --silent
if [ $? -ne 0 ]; then
    echo "❌ Extension build failed."
    exit 1
fi
echo "✅ Extension built successfully."
cd ..

# 4. Synchronize extension to ~/.gemini/extensions
echo "🔄 Synchronizing extension with Gemini CLI..."
mkdir -p "/home/zhenya/.gemini/extensions/rag-memory"
rm -rf /home/zhenya/.gemini/extensions/rag-memory/*
cp -r extension/* /home/zhenya/.gemini/extensions/rag-memory/
echo "✅ Extension synchronized."

# 5. Create a helper for the run command
echo "📝 Generating run_dist.sh..."
cat <<EOF > run_dist.sh
#!/bin/bash
# Configuration
BASE_DIR="\$(cd "\$(dirname "\$0")" && pwd)"
IMAGE_NAME="memory-architect-server"
CONFIG_FILE=".memory-env"

# Ensure memory.json exists locally to mount it for persistence
touch "\$BASE_DIR/server/memory.json"

# Set path for the extension to find the "server" command
# We use docker run as the "binary"
export MEMORY_SERVER_PATH="docker run -i --rm --env-file \$BASE_DIR/\$CONFIG_FILE -v \$BASE_DIR/server/memory.json:/root/memory.json \$IMAGE_NAME"

echo "🚀 Launching Gemini CLI with Dockerized MemoryArchitect..."

gemini 
  --extensions "\$BASE_DIR/extension/dist/index.js" 
  --prompt-interactive "System: Use skill 'memory-architect-skill'. All memories are stored in Docker. Confirm your readiness."
EOF

chmod +x run_dist.sh

echo "🎉 Setup complete! You can now run the system using: ./run_dist.sh"
