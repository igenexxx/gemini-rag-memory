#!/bin/bash

# Остановка при ошибке
set -e

echo "🚀 ЗАПУСК ПОЛНОЙ УСТАНОВКИ..."

# Проверка наличия файлов
if [ ! -f "./01_setup_server.sh" ] || [ ! -f "./02_setup_extension.sh" ]; then
    echo "❌ Ошибка: Скрипты установки (01_... или 02_...) не найдены в текущей директории."
    exit 1
fi

# Делаем скрипты исполняемыми
chmod +x 01_setup_server.sh
chmod +x 02_setup_extension.sh
chmod +x run_agent.sh

# Запускаем по очереди
echo "🔹 Шаг 1: Установка сервера..."
./01_setup_server.sh

echo "🔹 Шаг 2: Установка расширения..."
./02_setup_extension.sh

echo ""
echo "🎉 Установка завершена!"
echo "📂 Структура проекта:"
ls -d server extension run_agent.sh
echo ""
echo "👉 Теперь запустите: ./run_agent.sh"