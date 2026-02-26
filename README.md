# GoShop

MVP интернет-магазин с панелью управления. Бэкенд на Go.

## Быстрый старт

**Через Docker (рекомендуется):**

```bash
cp .env.example .env   # при необходимости отредактировать .env
docker-compose up --build
```

Сервис: `http://localhost:8080`. Проверка: `curl http://localhost:8080/api/health`

**Локально (Go 1.24+ и PostgreSQL):**

```bash
cp .env.example .env
go mod tidy
go run ./cmd/server
```

База должна быть создана (`createdb goshop` или через клиент). Миграции применяются при старте.

## Технологический стек

| Категория | Технология |
|-----------|------------|
| **Язык** | Go 1.24+ |
| **HTTP** | [Gin](https://github.com/gin-gonic/gin) — маршрутизация, middleware, JSON |
| **БД и ORM** | [GORM](https://gorm.io) — миграции, запросы, связи; БД — PostgreSQL |
| **Авторизация** | JWT (access + refresh), middleware для защищённых роутов |
| **Конфигурация** | Переменные окружения (env) или YAML |
| **Валидация** | [go-playground/validator](https://github.com/go-playground/validator) — теги на DTO |
| **Инфраструктура** | [Docker](https://www.docker.com) — сборка и запуск приложения и БД (образ + docker-compose) |

## Архитектура (примерная)

```
goshop_server/
├── cmd/
│   └── server/          ⮕ Точка входа, инициализация Gin и зависимостей
├── internal/
│   ├── handler/         ⮕ HTTP-обработчики (API: каталог, корзина, заказы, админка)
│   ├── service/         ⮕ Бизнес-логика (оркестрация вызовов репозиториев)
│   ├── repository/      ⮕ Работа с БД через GORM (CRUD по моделям)
│   ├── model/           ⮕ GORM-модели (User, Product, Order и т.д.)
│   └── middleware/      ⮕ Auth, CORS, логирование, recovery
├── pkg/                 ⮕ Переиспользуемый код (jwt, validator, response)
├── config/              ⮕ Конфигурация (env, yaml)
├── docs/                ⮕ Документация
└── go.mod
```

## Запуск

**Локально (нужен Go 1.24+ и PostgreSQL):**

```bash
go mod tidy
go run ./cmd/server
```

Переменные окружения: `PORT` (по умолчанию 8080), `DATABASE_URL` (по умолчанию `host=localhost user=postgres password=postgres dbname=goshop port=5432 sslmode=disable`).

**Через Docker:**

```bash
docker-compose up --build
```

Сервис доступен на порту 8080. Проверка: `GET http://localhost:8080/api/health` — ответ `{"status":"ok"}`.

## Полезные команды

| Действие | Команда |
|----------|---------|
| Сборка | `go build -o bin/server ./cmd/server` |
| Запуск | `go run ./cmd/server` |
| Зависимости | `go mod tidy` |
| Тесты | `go test ./...` |
| Docker: поднять | `docker-compose up -d` |
| Docker: логи | `docker-compose logs -f app` |
| Docker: остановить | `docker-compose down` |

**Swagger (OpenAPI):** интерактивная документация API доступна по адресу [http://localhost:8080/swagger/index.html](http://localhost:8080/swagger/index.html). Спецификация генерируется из комментариев в коде с помощью [swag](https://github.com/swaggo/swag). Установка CLI: `go install github.com/swaggo/swag/cmd/swag@latest`. После изменения аннотаций в хендлерах перегенерировать: `swag init -g cmd/server/main.go -o api/docs --parseDependency --parseInternal`.

**Проверка API (примеры):**

```bash
# Health
curl http://localhost:8080/api/health

# Публичные данные
curl http://localhost:8080/api/site
curl http://localhost:8080/api/categories
curl http://localhost:8080/api/products

# Регистрация и логин
curl -X POST http://localhost:8080/api/auth/register -H "Content-Type: application/json" -d '{"email":"admin@test.ru","password":"secret123"}'
curl -X POST http://localhost:8080/api/auth/login   -H "Content-Type: application/json" -d '{"email":"admin@test.ru","password":"secret123"}'
# В ответе accessToken — подставить в заголовок: Authorization: Bearer <token>
```

Первого пользователя с ролью `admin` нужно выдать вручную в БД. Из каталога `goshop_server` при запущенном Docker:

```bash
docker-compose exec postgres psql -U postgres -d goshop -c "UPDATE users SET role='admin' WHERE email='ВАШ_EMAIL';"
```

Подставьте свой email вместо `ВАШ_EMAIL`. Ответ `UPDATE 1` — одна строка обновлена.

## Документация

- [Обзор](docs/overview.md) — scope MVP, стек, границы системы.
- [Модели данных](docs/models.md) — User, Category, Product, Cart, Order, Review, Wishlist, **Site** (название и мета магазина), Settings, RefreshToken, **ImportJob** и др.
- [Бизнес-правила](docs/business-rules.md) — гостевой заказ, остатки, заявка магазину (email/Telegram), оплата ЮKassa (финальный этап).
- [Уведомления](docs/notifications.md) — получение заявки магазином (email, Telegram), письма клиенту (сброс пароля, статусы заказа).
- [Импорт товаров](docs/import.md) — массовая загрузка товаров из XLS, XLSX и CSV в панели управления (admin/manager).
