#!/bin/bash

# Configuration
PORT=8080
URL="http://localhost:$PORT/sse"
MAX_RETRIES=5
INITIAL_BACKOFF=1
TIMEOUT=2
LOG_FILE="verification.log"

echo "--- Verification Started at $(date) ---" >> "$LOG_FILE"

check_server() {
    # Using --max-time to prevent infinite hang
    # Using -I (HEAD) which should return 405 or 200 depending on server, 
    # but at least it won't hang like a full GET on an SSE endpoint.
    response=$(curl -s -o /dev/null -w "%{http_code}" --max-time "$TIMEOUT" "$URL")
    return_code=$?
    
    echo "Attempt: $1 | HTTP Response: $response | Curl Exit Code: $return_code" >> "$LOG_FILE"
    
    # HTTP 405 is actually a good sign for this MCP server on a HEAD/GET without right headers
    if [ "$response" == "405" ] || [ "$response" == "200" ]; then
        return 0
    fi
    return 1
}

retry_count=0
backoff=$INITIAL_BACKOFF

while [ $retry_count -lt $MAX_RETRIES ]; do
    if check_server $((retry_count + 1)); then
        echo "✅ Server is UP and responding (HTTP 405/200)."
        exit 0
    fi
    
    echo "⚠️ Server not ready. Retrying in ${backoff}s..."
    sleep $backoff
    
    retry_count=$((retry_count + 1))
    backoff=$((backoff * 2))
done

echo "❌ Server failed to respond after $MAX_RETRIES attempts."
exit 1
