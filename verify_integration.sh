#!/bin/bash

# Остановка при ошибке
set -e

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
SERVER_DIR="$SCRIPT_DIR/server"
BINARY="$SERVER_DIR/mcp-server"
CHROMA_URL="http://localhost:8000"

# Изоляция DOCKER_CONFIG для обхода багов credential-desktop.exe в WSL
DOCKER_CONFIG_DIR="$SCRIPT_DIR/.docker_config_test"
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

# Тестовый сценарий JSON-RPC
echo "🔌 [4/5] Последовательный запуск тестового сценария JSON-RPC через coproc..."

# Запускаем MCP сервер как сопроцесс (coprocess)
coproc SERVER { OLLAMA_BASE_URL=http://localhost:9999 "$BINARY" -transport=stdio 2>/dev/null; }

# Функция для отправки запроса и ожидания ответа
send_req() {
    local req="$1"
    # Отправляем в stdin сопроцесса
    echo "$req" >&"${SERVER[1]}"
    # Читаем одну строчку из stdout сопроцесса
    local resp
    read -r resp <&"${SERVER[0]}"
    echo "$resp"
}

# 1. Вызов initialize
RESPONSE_INIT=$(send_req '{"jsonrpc":"2.0","method":"initialize","params":{"protocolVersion":"2024-11-05","capabilities":{},"clientInfo":{"name":"verify-client","version":"1.0"}},"id":1}')
echo "📥 Init Response: $RESPONSE_INIT"

# 2. Отправка initialized уведомления (не требует ответа)
echo '{"jsonrpc":"2.0","method":"notifications/initialized"}' >&"${SERVER[1]}"

# 3. Сохранение данных проекта
RESPONSE_SAVE_PROJ=$(send_req '{"jsonrpc":"2.0","method":"tools/call","params":{"name":"save_data","arguments":{"content":"React Query caching rules: use staleTime of 5 minutes","scope":"project","target_id":"test-project"}},"id":2}')
echo "📥 Save Project Response: $RESPONSE_SAVE_PROJ"

# 4. Сохранение данных задачи
RESPONSE_SAVE_TASK=$(send_req '{"jsonrpc":"2.0","method":"tools/call","params":{"name":"save_data","arguments":{"content":"Fix CORS error by adding Access-Control-Allow-Origin header","scope":"task","target_id":"test-task"}},"id":3}')
echo "📥 Save Task Response: $RESPONSE_SAVE_TASK"

# 5. Поиск по проекту
RESPONSE_QUERY_PROJ=$(send_req '{"jsonrpc":"2.0","method":"tools/call","params":{"name":"query_data","arguments":{"query":"caching rules","scope":"project","target_id":"test-project"}},"id":4}')
echo "📥 Query Project Response: $RESPONSE_QUERY_PROJ"

# 6. Поиск по задаче
RESPONSE_QUERY_TASK=$(send_req '{"jsonrpc":"2.0","method":"tools/call","params":{"name":"query_data","arguments":{"query":"CORS error","scope":"task","target_id":"test-task"}},"id":5}')
echo "📥 Query Task Response: $RESPONSE_QUERY_TASK"

# 7. Удаление данных проекта
RESPONSE_DEL_PROJ=$(send_req '{"jsonrpc":"2.0","method":"tools/call","params":{"name":"delete_data","arguments":{"scope":"project","target_id":"test-project"}},"id":6}')
echo "📥 Delete Project Response: $RESPONSE_DEL_PROJ"

# 8. Удаление данных задачи
RESPONSE_DEL_TASK=$(send_req '{"jsonrpc":"2.0","method":"tools/call","params":{"name":"delete_data","arguments":{"scope":"task","target_id":"test-task"}},"id":7}')
echo "📥 Delete Task Response: $RESPONSE_DEL_TASK"

# Мягко убиваем сопроцесс
kill "$SERVER_PID" 2>/dev/null || true

echo "🔍 [5/5] Верификация результатов..."

IS_OK=true

# 1. Проверяем сохранение проекта
if ! echo "$RESPONSE_SAVE_PROJ" | grep -q "Saved ✓.*scope=project"; then
    echo "❌ Ошибка: Не удалось сохранить данные в scope=project"
    IS_OK=false
fi

# 2. Проверяем сохранение задачи
if ! echo "$RESPONSE_SAVE_TASK" | grep -q "Saved ✓.*scope=task"; then
    echo "❌ Ошибка: Не удалось сохранить данные в scope=task"
    IS_OK=false
fi

# 3. Проверяем семантический поиск по caching rules в проекте
if ! echo "$RESPONSE_QUERY_PROJ" | grep -q "staleTime"; then
    echo "❌ Ошибка: Поиск не вернул ожидаемый контент проекта ('staleTime')"
    IS_OK=false
fi

# 4. Проверяем семантический поиск по CORS в задаче
if ! echo "$RESPONSE_QUERY_TASK" | grep -q "Access-Control"; then
    echo "❌ Ошибка: Поиск не вернул ожидаемый контент задачи ('Access-Control')"
    IS_OK=false
fi

# 5. Проверяем удаление данных проекта
if ! echo "$RESPONSE_DEL_PROJ" | grep -q "Deleted 1 items for project/test-project"; then
    echo "❌ Ошибка: Данные проекта не были удалены"
    IS_OK=false
fi

# 6. Проверяем удаление данных задачи
if ! echo "$RESPONSE_DEL_TASK" | grep -q "Deleted 1 items for task/test-task"; then
    echo "❌ Ошибка: Данные задачи не были удалены"
    IS_OK=false
fi

if [ "$IS_OK" = true ]; then
    echo "🎉 Все тесты интеграции успешно пройдены!"
else
    echo "❌ Ошибка: Некоторые тесты интеграции провалились."
fi

# Очистка контейнеров
echo "🧹 Очистка: Остановка Docker-контейнеров..."
docker compose -f "$SERVER_DIR/docker-compose.yml" down
rm -rf "$DOCKER_CONFIG_DIR"

if [ "$IS_OK" = true ]; then
    exit 0
else
    exit 1
fi
