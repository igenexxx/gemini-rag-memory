#!/bin/bash

BASE_DIR="$(cd "$(dirname "$0")" && pwd)"
SERVER_DIR="$BASE_DIR/server"
EXT_DIR="$BASE_DIR/extension"

echo "🤖 Запуск Gemini RAG Agent..."

# 1. Проверка Docker
if ! docker info > /dev/null 2>&1; then
    echo "❌ Ошибка: Docker не запущен."
    exit 1
fi

# 2. Запуск сервера памяти
if ! docker compose -f "$SERVER_DIR/docker-compose.yml" ps | grep -q "mcp-server"; then
    echo "🔄 Поднимаем сервер памяти..."
    docker compose -f "$SERVER_DIR/docker-compose.yml" up -d --build --pull always
    sleep 5
else
    echo "✅ Сервер памяти работает."
fi

# 3. Регистрация сервера в CLI (если еще нет)
if ! gemini mcp list | grep -q "memory"; then
    echo "➕ Регистрируем сервер 'memory'..."
    gemini mcp add memory --url http://localhost:8080/sse
fi

echo "🚀 Запуск чата..."

# 4. Запуск. 
# Мы используем --extensions для подключения инструментов.
# Чтобы активировать конкретный скилл 'MemoryArchitect' из SKILL.md,
# мы даем начальную команду "use skill MemoryArchitect".
# Это самый надежный способ для вашей версии CLI.

gemini \
  --extensions "$EXT_DIR/dist/index.js" \
  --prompt-interactive "System: Use skill 'MemoryArchitect'. Confirm that you are ready to use the vector database."