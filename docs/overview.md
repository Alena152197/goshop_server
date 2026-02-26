# Обзор бэкенда GoShop

Сервер интернет-магазина GoShop на Go: scope MVP, стек, границы системы.

---

## Scope MVP

- **Одна валюта** на весь магазин — задаётся в `Settings.currency` (например `RUB`). Мультивалютность вне MVP.
- **Один язык** интерфейса (и контента). Мультиязычность вне MVP.
- **Название магазина и метаданные сайта** (title, description, логотип, контакты, Open Graph) управляются из панели управления через модель **Site** (синглтон). Публичный API отдаёт эти данные для рендера шапки, подвала и SEO-тегов.

---

## Стек и назначение

- **Язык:** Go.
- **API:** REST (или REST + при необходимости WebSocket для уведомлений в админке).
- **БД:** реляционная (PostgreSQL или аналог); модели и связи — [models.md](models.md), индексы и медиа — [database.md](database.md).
- **Аутентификация:** JWT (access + refresh опционально), OAuth Яндекс; роли и права — [roles.md](roles.md).
- **Платежи:** ЮKassa (подключается на финальном этапе); до этого новые заказы приходят магазину по email и/или в Telegram. Бизнес-правила заказов и оплаты — [business-rules.md](business-rules.md).
- **Уведомления:** получение заявки магазином (email, Telegram), email клиенту (сброс пароля, статусы заказа); см. [notifications.md](notifications.md).
- **Валидация входящих данных:** [validation.md](validation.md).

---

## Документация

| Документ | Содержание |
|----------|------------|
| [models.md](models.md) | Модели данных: поля, связи, роли/статусы сущностей |
| [database.md](database.md) | Индексы, медиа (хранилище файлов), миграции |
| [roles.md](roles.md) | Права ролей (admin, manager, user) в панели управления |
| [business-rules.md](business-rules.md) | Гостевой заказ, остатки, возвраты |
| [notifications.md](notifications.md) | Уведомления: заявка магазину (email, Telegram), письма клиенту |
| [validation.md](validation.md) | Валидация ключевых полей API |
| [import.md](import.md) | Импорт товаров из XLS, XLSX, CSV |
| [changelog.md](changelog.md) | История изменений документации |