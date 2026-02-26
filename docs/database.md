# База данных и хранилище

Индексы, медиафайлы и рекомендации по миграциям для бэкенда на Go.

---

## Медиа (файлы)

Поля `url` в сущностях (ProductImage.url, Category.image, User.avatar и т.д.) хранят URL после загрузки файла в хранилище.

- **Варианты хранилища:** локальный диск (папка + base URL) или S3-совместимое хранилище.
- Отдельной таблицы Media для MVP не требуется; метаданные (alt, sortOrder) — в сущностях (ProductImage и т.д.).

---

## Рекомендуемые индексы

- **Site:** одна запись (синглтон); при необходимости первичный ключ `id`.
- **Category:** `slug` (unique).
- **Brand:** `slug` (unique).
- **Product:** `slug` (unique), `categoryId`, `brandId`, `unitId`.
- **ProductCategory:** уникальность по `(productId, categoryId)`.
- **Tag:** `slug` (unique).
- **ProductTag:** уникальность по `(productId, tagId)`.
- **RelatedProduct:** уникальность по `(productId, relatedProductId)`, индекс по `productId`.
- **StockAlert:** `productId`, `email`, уникальность по `(productId, email)` или по `(productId, userId)` где userId не null.
- **ReturnRequest:** `orderId`, `status`, `userId`.
- **Unit:** `slug` (unique).
- **Order:** `userId`, `assignedToId`, `guestEmail` (поиск гостевых заказов), `status`, `createdAt`, `deliveryOptionId`.
- **Payment:** `orderId`, `externalId`.
- **Refund:** `orderId`, `paymentId`.
- **Review:** `productId`, `status`.
- **User:** `email`.
- **Account:** уникальный индекс по `(provider, providerAccountId)`.
- **CartItem:** уникальность по `(cartId, productId)`.
- **Wishlist:** уникальность по `(userId, productId)`.
- **NewsletterSubscriber:** `email` (unique), `isActive`.
- **ImportJob:** `userId`, `createdAt` (поиск по пользователю и дате).

Миграции (например, goose, golang-migrate) хранить в репозитории и применять при деплое.
