# GoShop Backend — руководство для агента

Бэкенд MVP интернет-магазина на **Go** (Gin, GORM, PostgreSQL). Этот файл задаёт контекст для AI-агента при правках в репозитории.

---

## Стек и границы

- **Язык:** Go 1.24+
- **API:** REST; маршрутизация и JSON — Gin.
- **БД:** PostgreSQL, доступ через GORM (модели в `internal/model`, миграции при старте).
- **Аутентификация:** JWT (access); роли: `user`, `manager`, `admin`. Middleware в `internal/middleware`.
- **Уведомления:** новые заказы — email и/или Telegram; сброс пароля — email. ЮKassa подключается в конце (оплата заказов).

Полный scope и правила — в **docs/**: [overview.md](docs/overview.md), [models.md](docs/models.md), [business-rules.md](docs/business-rules.md), [validation.md](docs/validation.md), [roles.md](docs/roles.md).

---

## Структура кода

| Путь | Назначение |
|------|------------|
| `cmd/server/` | Точка входа, инициализация Gin, БД, роутера |
| `config/` | Загрузка конфига из env |
| `internal/handler/` | HTTP-обработчики (публичные, auth, admin) |
| `internal/service/` | Бизнес-логика (например, импорт товаров) |
| `internal/repository/` | Работа с БД (GORM), CRUD по моделям |
| `internal/model/` | GORM-модели; поля и связи по docs/models.md |
| `internal/middleware/` | DB в контекст, JWT, роли, notifier |
| `internal/router/` | Регистрация маршрутов, группы (public / auth / admin) |
| `internal/notify/` | Отправка email и Telegram (новый заказ) |
| `internal/audit/` | Запись в AuditLog при действиях в админке |
| `internal/payment/` | Клиент ЮKassa (создание платежа, опционально) |
| `pkg/jwt/` | Генерация и парсинг JWT |

Новый функционал: handler → при необходимости service → repository; валидация входящих данных (в т.ч. по docs/validation.md).

---

## Конвенции

- **Конфиг:** только переменные окружения (см. `.env.example`). Никаких хардкод-секретов в коде.
- **Ответы API:** JSON; при ошибках — `gin.H{"error": "..."}` с подходящим HTTP-кодом.
- **Права:** админские маршруты под `RequireRole(admin, manager)`; доступ к настройкам/пользователям — только admin (см. docs/roles.md).
- **Документация:** при изменении поведения или контрактов API — обновлять соответствующий файл в `docs/` и при необходимости [docs/changelog.md](docs/changelog.md).

---

## Что проверять при изменениях

1. Импорты и сборка: `go build ./cmd/server`.
2. Новые env — добавить в `.env.example` с кратким комментарием.
3. Новые сущности или поля — согласовать с [docs/models.md](docs/models.md) и [docs/database.md](docs/database.md).
4. Валидация ввода — по [docs/validation.md](docs/validation.md); для заказов и гостя — по [docs/business-rules.md](docs/business-rules.md).

Ответы пользователю — на русском; решения — конкретные (что менять в коде/файлах), с указанием цели правок.
