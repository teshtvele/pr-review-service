.PHONY: build run test clean docker-build docker-run docker-stop

# Сборка приложения
build:
	go build -o bin/pr-review-service ./cmd/main.go

# Запуск приложения локально
run:
	go run ./cmd/main.go

# Запуск тестов
test:
	go test -v ./...

# Запуск интеграционных тестов (требует Docker)
integration-test:
	./integration_test.sh

# Запуск демонстрационного скрипта API
demo:
	./test_api.sh

# Очистка артефактов сборки
clean:
	rm -rf bin/

# Сборка Docker образа
docker-build:
	docker-compose build

# Запуск с Docker Compose
docker-run:
	docker-compose up -d

# Остановка Docker Compose
docker-stop:
	docker-compose down

# Запуск с логами
docker-logs:
	docker-compose up

# Форматирование кода
fmt:
	go fmt ./...

# Линтинг кода (требует установки golangci-lint)
lint:
	golangci-lint run

# Загрузка зависимостей
deps:
	go mod download
	go mod tidy

# Показать справку
help:
	@echo "Доступные команды:"
	@echo "  build            - Сборка приложения"
	@echo "  run              - Запуск приложения локально"
	@echo "  test             - Запуск unit тестов"
	@echo "  integration-test - Запуск интеграционных тестов с Docker"
	@echo "  demo             - Запуск демонстрационного скрипта API"
	@echo "  clean            - Очистка артефактов сборки"
	@echo "  docker-build     - Сборка Docker образа"
	@echo "  docker-run       - Запуск с Docker Compose (в фоне)"
	@echo "  docker-logs      - Запуск с Docker Compose (с логами)"
	@echo "  docker-stop      - Остановка Docker Compose"
	@echo "  fmt              - Форматирование кода"
	@echo "  lint             - Линтинг кода"
	@echo "  deps             - Загрузка и упорядочивание зависимостей"
	@echo "  help             - Показать эту справку"
