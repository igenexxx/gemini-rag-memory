#!/bin/bash

# Остановка при ошибке
set -e

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
SERVER_DIR="$SCRIPT_DIR/server"
BINARY="$SERVER_DIR/mcp-server"
CHROMA_URL="http://localhost:8000"

# Создаем изолированную директорию для Docker config, чтобы обойти ошибку credential-desktop.exe в WSL
DOCKER_CONFIG_DIR="$SCRIPT_DIR/.docker_config"
mkdir -p "$DOCKER_CONFIG_DIR"
echo '{}' > "$DOCKER_CONFIG_DIR/config.json"
export DOCKER_CONFIG="$DOCKER_CONFIG_DIR"

echo "🧪 [1/5] Запуск ChromaDB в Docker..."
docker compose -f "$SERVER_DIR/docker-compose.yml" up -d chromadb

# Ожидание готовности ChromaDB
echo "⏳ [2/5] Ожидание готовности ChromaDB..."
MAX_RETRIES=15
count=0
ready=false

while [ $count -lt $MAX_RETRIES ]; do
    if curl -s "$CHROMA_URL/api/v1/heartbeat" > /dev/null; then
        ready=true
        break
    fi
    sleep 1
    count=$((count + 1))
done

if [ "$ready" = false ]; then
    echo "❌ Ошибка: ChromaDB не отвечает на $CHROMA_URL"
    docker compose -f "$SERVER_DIR/docker-compose.yml" down
    rm -rf "$DOCKER_CONFIG_DIR"
    exit 1
fi
echo "✅ ChromaDB успешно запущен и отвечает."

# Компиляция сервера
echo "🔨 [3/5] Компиляция MCP сервера..."
(cd "$SERVER_DIR" && go build -o mcp-server cmd/main.go)
echo "✅ Сборка завершена."

# Пробный запрос через stdio
echo "🔌 [4/5] Отправка пробного JSON-RPC запроса (initialize) к серверу через stdio..."
INIT_REQ='{"jsonrpc":"2.0","method":"initialize","params":{"protocolVersion":"2024-11-05","capabilities":{},"clientInfo":{"name":"verify-client","version":"1.0"}},"id":1}'

# Запуск сервера, отправка запроса и чтение ответа
RESPONSE=$(echo "$INIT_REQ" | OLLAMA_BASE_URL=http://localhost:9999 "$BINARY" -transport=stdio 2>/dev/null || true)

echo "📥 Ответ сервера:"
echo "$RESPONSE"

# Проверка корректности ответа
if echo "$RESPONSE" | grep -q "capabilities"; then
    echo "🎉 [5/5] Проверка успешна! Сервер корректно обработал JSON-RPC запрос и вернул capabilities."
    SUCCESS=true
else
    echo "❌ Ошибка: Сервер вернул некорректный ответ или завершился с ошибкой."
    SUCCESS=false
fi

# Остановка контейнера
echo "🧹 Очистка: Остановка Docker-контейнеров..."
docker compose -f "$SERVER_DIR/docker-compose.yml" down
rm -rf "$DOCKER_CONFIG_DIR"

if [ "$SUCCESS" = true ]; then
    exit 0
else
    exit 1
fi
