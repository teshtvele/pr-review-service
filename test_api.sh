#!/bin/bash

# Скрипт тестирования API для PR Review Service
# Этот скрипт демонстрирует функциональность PR Review Service

BASE_URL="http://localhost:8080"

echo "🚀 Тестирование API PR Review Service"
echo "===================================="

# Проверка здоровья сервиса
echo "1. Проверка здоровья сервиса"
curl -s -X GET "$BASE_URL/health" | jq .
echo -e "\n"

# Create team
echo "2. Создание команды Backend"
curl -s -X POST "$BASE_URL/team/add" \
  -H "Content-Type: application/json" \
  -d '{
    "team_name": "backend",
    "members": [
      {"user_id": "alice", "username": "Alice Smith", "is_active": true},
      {"user_id": "bob", "username": "Bob Johnson", "is_active": true},
      {"user_id": "charlie", "username": "Charlie Brown", "is_active": true},
      {"user_id": "dave", "username": "Dave Wilson", "is_active": false}
    ]
  }' | jq .
echo -e "\n"

# Get team
echo "3. Получение команды Backend"
curl -s -X GET "$BASE_URL/team/get?team_name=backend" | jq .
echo -e "\n"

# Create PR
echo "4. Создание Pull Request"
curl -s -X POST "$BASE_URL/pullRequest/create" \
  -H "Content-Type: application/json" \
  -d '{
    "pull_request_id": "pr-1001",
    "pull_request_name": "Add user authentication",
    "author_id": "alice"
  }' | jq .
echo -e "\n"

# Create another PR
echo "5. Создание еще одного Pull Request"
curl -s -X POST "$BASE_URL/pullRequest/create" \
  -H "Content-Type: application/json" \
  -d '{
    "pull_request_id": "pr-1002", 
    "pull_request_name": "Fix database connection",
    "author_id": "bob"
  }' | jq .
echo -e "\n"

# Get user reviews
echo "6. Получение назначений ревью для Bob"
curl -s -X GET "$BASE_URL/users/getReview?user_id=bob" | jq .
echo -e "\n"

# Reassign reviewer
echo "7. Переназначение ревьюера для PR-1001"
curl -s -X POST "$BASE_URL/pullRequest/reassign" \
  -H "Content-Type: application/json" \
  -d '{
    "pull_request_id": "pr-1001",
    "old_user_id": "bob"
  }' | jq .
echo -e "\n"

# Deactivate user
echo "8. Деактивация Charlie"
curl -s -X POST "$BASE_URL/users/setIsActive" \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": "charlie",
    "is_active": false
  }' | jq .
echo -e "\n"

# Merge PR
echo "9. Слияние PR-1001"
curl -s -X POST "$BASE_URL/pullRequest/merge" \
  -H "Content-Type: application/json" \
  -d '{
    "pull_request_id": "pr-1001"
  }' | jq .
echo -e "\n"

# Try to reassign on merged PR (should fail)
echo "10. Попытка переназначить на слитом PR (должна провалиться)"
curl -s -X POST "$BASE_URL/pullRequest/reassign" \
  -H "Content-Type: application/json" \
  -d '{
    "pull_request_id": "pr-1001",
    "old_user_id": "charlie"
  }' | jq .
echo -e "\n"

# Get statistics
echo "11. Получение статистики сервиса"
curl -s -X GET "$BASE_URL/statistics" | jq .
echo -e "\n"

# Create second team
echo "12. Создание команды Frontend"
curl -s -X POST "$BASE_URL/team/add" \
  -H "Content-Type: application/json" \
  -d '{
    "team_name": "frontend",
    "members": [
      {"user_id": "eve", "username": "Eve Davis", "is_active": true},
      {"user_id": "frank", "username": "Frank Miller", "is_active": true}
    ]
  }' | jq .
echo -e "\n"

# Create PR with frontend author
echo "13. Создание PR с автором из Frontend"
curl -s -X POST "$BASE_URL/pullRequest/create" \
  -H "Content-Type: application/json" \
  -d '{
    "pull_request_id": "pr-2001",
    "pull_request_name": "Update UI components", 
    "author_id": "eve"
  }' | jq .
echo -e "\n"

# Final statistics
echo "14. Финальная статистика сервиса"
curl -s -X GET "$BASE_URL/statistics" | jq .
echo -e "\n"

echo "✅ Тестирование API завершено!"
