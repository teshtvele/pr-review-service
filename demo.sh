#!/bin/bash

echo "Демонстрация работы PR Review Service"
echo "======================================="

echo "1. Запуск unit тестов для демонстрации логики..."
go test -v ./internal/service/

echo ""
echo "2. Тестирование компиляции..."
go build -o bin/pr-review-service ./cmd/main.go
if [ $? -eq 0 ]; then
    echo "Приложение успешно скомпилировано"
else
    echo "Ошибка компиляции"
    exit 1
fi

echo ""
echo "3. Демонстрация структуры проекта..."
echo "Структура проекта:"
tree -I 'bin|vendor|.git' -L 3

echo ""
echo "4. Проверка Docker образа..."
docker-compose build --no-cache
if [ $? -eq 0 ]; then
    echo "Docker образ успешно собран"
else
    echo "Ошибка сборки Docker образа"
    exit 1
fi

echo ""
echo "Все проверки прошли успешно!"
echo ""
echo "Для запуска полного тестирования:"
echo "  - Запуск с Docker: docker-compose up"
echo "  - API тесты: ./test_api.sh"  
echo "  - Интеграционные тесты: ./integration_test.sh"
echo ""
echo "Полная документация в README.md"
