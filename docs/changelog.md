# История изменений документации

---

## 2025-02-03

- **Swagger (OpenAPI):** добавлены swag + gin-swagger: спецификация в `api/docs/`, маршрут `GET /swagger/*any` для Swagger UI. Документирован эндпоинт `GET /api/health`; остальные можно добавлять аннотациями и регенерацией (`swag init -g cmd/server/main.go -o api/docs --parseDependency --parseInternal`). В README — установка CLI и ссылка на http://localhost:8080/swagger/index.html.
- **Заявка магазину по email и Telegram:** новые заказы приходят магазину по email (на `Site.contactEmail`) и/или в Telegram (Bot API). Описано в [notifications.md](notifications.md), учтено в [business-rules.md](business-rules.md) и [overview.md](overview.md).
- **ЮKassa в конце:** оплата через ЮKassa подключается на финальном этапе; до этого заказы обрабатываются вручную по уведомлениям. Уточнено в [overview.md](overview.md), [business-rules.md](business-rules.md).
- В [README.md](../README.md) добавлены ссылки на обзор, бизнес-правила и уведомления.
