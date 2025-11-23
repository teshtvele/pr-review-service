#!/bin/bash

# Интеграционный тест, который запускает сервис и выполняет базовые API тесты
# Это демонстрирует, что сервис работает end-to-end

echo "Запуск интеграционного тестирования"
echo "====================================="

# Start services in background
echo "Запуск сервисов..."
docker-compose up -d

# Wait for services to be ready
echo "Ожидание запуска сервисов..."
sleep 10

# Check if service is healthy
echo "Проверка состояния здоровья..."
for i in {1..30}; do
    if curl -s http://localhost:8080/health > /dev/null 2>&1; then
        echo "Сервис готов к работе"
        break
    fi
    echo "Ожидание сервиса... ($i/30)"
    sleep 2
done

# Run API tests
echo "Запуск базовых API тестов..."

# Test health endpoint
echo "Тестирование эндпойнта здоровья..."
HEALTH_RESPONSE=$(curl -s http://localhost:8080/health)
if echo "$HEALTH_RESPONSE" | grep -q "healthy"; then
    echo "Проверка здоровья пройдена"
else
    echo "Проверка здоровья провалена"
    exit 1
fi

# Test creating a team
echo "Тестирование создания команды..."
TEAM_RESPONSE=$(curl -s -w "%{http_code}" -X POST http://localhost:8080/team/add \
  -H "Content-Type: application/json" \
  -d '{
    "team_name": "test-team",
    "members": [
      {"user_id": "test1", "username": "Test User 1", "is_active": true},
      {"user_id": "test2", "username": "Test User 2", "is_active": true}
    ]
  }')

if [[ "$TEAM_RESPONSE" == *"201"* ]]; then
    echo "Создание команды пройдено"
else
    echo "Создание команды провалено: $TEAM_RESPONSE"
    exit 1
fi

# Test creating a PR
echo "Тестирование создания PR..."
PR_RESPONSE=$(curl -s -w "%{http_code}" -X POST http://localhost:8080/pullRequest/create \
  -H "Content-Type: application/json" \
  -d '{
    "pull_request_id": "test-pr-1",
    "pull_request_name": "Test PR",
    "author_id": "test1"
  }')

if [[ "$PR_RESPONSE" == *"201"* ]]; then
    echo "Создание PR пройдено"
else
    echo "Создание PR провалено: $PR_RESPONSE"
    exit 1
fi

# Test getting statistics
echo "Тестирование статистики..."
STATS_RESPONSE=$(curl -s -w "%{http_code}" http://localhost:8080/statistics)
if [[ "$STATS_RESPONSE" == *"200"* ]]; then
    echo "Эндпойнт статистики пройден"
else
    echo "Эндпойнт статистики провален: $STATS_RESPONSE"
    exit 1
fi

echo "Все интеграционные тесты пройдены!"

# Clean up
echo "Очистка..."
docker-compose down

echo "Интеграционный тест успешно завершен"
