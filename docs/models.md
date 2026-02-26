# Модели данных

MVP интернет-магазин GoShop, панель управления. Описание сущностей, полей и связей — см. также [overview.md](overview.md), [database.md](database.md).

---

### User

Профиль и аутентификация (email/пароль и OAuth — см. Account).

- **Поля:** `id`, `role` (default `"user"`), `email` (unique, nullable при регистрации только через OAuth до заполнения), `emailVerified`, `phone`, `city`, `name`, `avatar`, `password` (nullable для входа только через OAuth), `isBlocked` (default false), `blockedAt`, `blockReason`, `createdAt`, `updatedAt`.
- **Роли:** `user` | `manager` | `admin`.
- **Связи:** `Order[]`, `AssignedOrder[]` (заказы, где пользователь назначен менеджером), `Review[]`, `Wishlist[]`, `StockAlert[]`, `ReturnRequest[]`, `Cart?`, `UserAddress[]`, `RefreshToken[]`, `PasswordResetToken[]`, `Account[]`, `AuditLog[]`, `OrderStatusHistory[]`.

---

### RefreshToken

Refresh-токены для продления сессии (опционально при JWT).

- **Поля:** `id`, `userId`, `token` (unique), `expiresAt`, `createdAt`.
- **Связи:** `User`. Cascade при удалении пользователя.

---

### PasswordResetToken

Токен для восстановления пароля («Забыл пароль»).

- **Поля:** `id`, `userId`, `token` (unique), `expiresAt`, `createdAt`.
- **Связи:** `User`. Cascade при удалении пользователя.

---

### Account (OAuth)

Привязка пользователя к внешнему провайдеру (Яндекс). Вход «Войти через Яндекс» создаёт User при первом входе (по email из профиля Яндекса) или связывает с существующим.

- **Поля:** `id`, `userId`, `provider` (`yandex`), `providerAccountId`, `accessToken`, `refreshToken`, `expiresAt`, `createdAt`, `updatedAt`.
- **Уникально:** `(provider, providerAccountId)`. У одного User — одна запись на провайдер.
- **Связи:** `User`. Cascade при удалении пользователя.

---

### Category

Иерархия категорий (дерево).

- **Поля:** `id`, `name`, `slug` (unique), `description`, `image`, `parentId`, `sortOrder`, `isActive` (default true), `metaTitle`, `metaDescription`, `createdAt`, `updatedAt`.
- **Связи:** `parent` Category?, `children` Category[], `Product[]` (основная категория товара — Product.categoryId), `ProductCategory[]` (дополнительные привязки товаров к категории).

---

### Brand

Бренд товара: для фильтра в каталоге и отображения на карточке товара.

- **Поля:** `id`, `name`, `slug` (unique), `logo` (URL, nullable), `description` (nullable), `isActive` (default true), `sortOrder`, `createdAt`, `updatedAt`.
- **Связи:** `Product[]`. При удалении бренда у товаров `brandId` обнуляется (SET NULL) или по правилу проекта.

---

### Unit

Справочник единиц измерения (шт., кг, упак. и т.д.): единый список в админке и консистентность в каталоге. Опционально для MVP — при отсутствии используется строковое поле `Product.unit`.

- **Поля:** `id`, `name`, `slug` (unique), `symbol` (nullable — например «шт.», «кг»), `sortOrder`, `createdAt`, `updatedAt`.
- **Связи:** `Product[]`. При удалении единицы у товаров `unitId` обнуляется (SET NULL), при этом `Product.unit` (строка) остаётся как fallback.

---

### Supplier

Справочник поставщиков товаров (аналогично брендам): название, slug, описание, активность. Управление в админке (список, создание, редактирование, удаление). Товар ссылается на поставщика через `Product.supplierId` (nullable).

- **Поля:** `id`, `name`, `slug` (unique), `description`, `isActive` (default true), `sortOrder`, `createdAt`, `updatedAt`.
- **Связи:** `Product[]`. При удалении поставщика у товаров `supplierId` обнуляется (SET NULL) или по правилу проекта.

---

### Product

Карточка товара: цены, остатки, характеристики.

- **Поля:** `id`, `sku`, `slug` (unique), `title`, `description`, `categoryId`, `brandId` (nullable), `supplierId` (nullable — ссылка на Supplier), `unitId` (nullable — ссылка на Unit; при null используется поле `unit`), `tags` (JSON — свободные теги; при использовании сущности Tag см. ProductTag), `price`, `discountPrice`, `unit` (default `"piece"` — шт.; варианты: `kg`, `pack` и т.д.; дублирует Unit при наличии unitId), `stockQuantity`, `inStock`, `isPublished` (default true), `deliveryTime` (текст, например «2–3 дня»), `rating`, `specifications` (JSON), `metaTitle`, `metaDescription`, `createdAt`, `updatedAt`.
- **Связи:** `Category`, `Brand?`, `Supplier?`, `Unit?`, `ProductImage[]`, `ProductVariant[]`, `ProductCategory[]` (дополнительные категории; основная — categoryId), `ProductTag[]`, `RelatedProduct[]` (связанные/сопутствующие товары), `StockAlert[]`, `Review[]`, `CartItem[]`, `OrderItem[]`, `Wishlist[]`. При наличии вариантов (размер/цвет) часть полей (sku, price, stockQuantity) переносится на уровень **ProductVariant**; базовая карточка Product хранит общие title, description, categoryId и т.д.
- **Импорт:** товары можно массово создавать/обновлять из файлов XLS, XLSX и CSV; маппинг колонок и правила — см. [import.md](import.md). Обновление по `sku` или `slug`; при отсутствии — создание. Итоги импорта фиксируются в **ImportJob**.

---

### ProductImage

Изображения товара с порядком.

- **Поля:** `id`, `productId`, `url`, `alt`, `sortOrder`, `createdAt`.
- **Связи:** `Product`. Cascade при удалении товара.

---

### ProductVariant

Вариант товара (размер, цвет и т.д.): свой SKU, цена и остаток. Опционально для MVP — если товар без вариантов, используются поля price, sku, stockQuantity на уровне Product.

- **Поля:** `id`, `productId`, `sku` (unique), `name` (например «42 / синий» или «XL»), `price`, `discountPrice` (nullable), `stockQuantity`, `sortOrder`, `createdAt`, `updatedAt`.
- **Связи:** `Product`. Cascade при удалении товара. При использовании вариантов CartItem и OrderItem ссылаются на `productVariantId` (nullable); если null — позиция привязана к Product без варианта.
- **Примечание:** импорт товаров (import.md) может создавать/обновлять варианты по колонкам или отдельным листам/файлам.

---

### ProductCategory

Связь многие-ко-многим «товар — дополнительная категория»: один товар может отображаться в нескольких разделах каталога. Основная категория — `Product.categoryId`; эта таблица только для дополнительных. Опционально для MVP — при одном разделе на товар не используется.

- **Поля:** `id`, `productId`, `categoryId`, `sortOrder` (nullable), `createdAt`.
- **Уникально:** `(productId, categoryId)`. Не дублировать основную категорию (Product.categoryId).
- **Связи:** `Product`, `Category`. Cascade при удалении товара или категории.

---

### Tag

Справочник тегов для фильтрации в каталоге и управления в админке. Опционально для MVP — при использовании достаточно `Product.tags` (JSON).

- **Поля:** `id`, `name`, `slug` (unique), `sortOrder`, `createdAt`, `updatedAt`.
- **Связи:** `ProductTag[]`. При удалении тега связи ProductTag удаляются (Cascade).

---

### ProductTag

Связь товара и тега (многие-ко-многим). Для фильтра «по тегу» и блока тегов в карточке товара.

- **Поля:** `id`, `productId`, `tagId`, `createdAt`.
- **Уникально:** `(productId, tagId)`.
- **Связи:** `Product`, `Tag`. Cascade при удалении товара или тега.

---

### RelatedProduct

Связь «с этим товаром покупают» / «похожие товары»: пара товаров для блоков рекомендаций в карточке и корзине. Опционально для MVP.

- **Поля:** `id`, `productId`, `relatedProductId`, `sortOrder` (nullable), `createdAt`.
- **Уникально:** `(productId, relatedProductId)`. Не дублировать обратную пару (A→B и B→A — по правилу проекта одна или обе).
- **Связи:** `Product` (productId), `Product` (relatedProductId). Cascade при удалении любого из товаров — удалять записи, где он участвует. Оба товара должны существовать (Restrict или проверка при создании).

---

### StockAlert

Подписка «уведомить, когда товар появится в наличии»: клиент оставляет email (или привязка к User). Опционально для MVP.

- **Поля:** `id`, `productId`, `email` (обязателен для гостя), `userId` (nullable — при авторизации можно привязать к пользователю), `status` (`pending` | `notified`), `notifiedAt` (nullable), `createdAt`.
- **Уникально:** `(productId, email)` или `(productId, userId)` при userId не null, иначе `(productId, email)` — одна подписка на товар с одного адреса.
- **Связи:** `Product`, `User?`. Cascade при удалении товара; при удалении пользователя `userId` обнуляется (SET NULL), подписка по email сохраняется.

---

### Cart

Корзина пользователя (одна на пользователя).

- **Поля:** `id`, `userId` (unique), `createdAt`, `updatedAt`.
- **Связи:** `User`, `CartItem[]`. Cascade при удалении пользователя.

---

### UserAddress

Сохранённые адреса доставки пользователя (удобно при повторных заказах).

- **Поля:** `id`, `userId`, `label`, `city`, `street`, `building`, `apartment`, `phone`, `isDefault` (default false), `createdAt`, `updatedAt`.
- **Связи:** `User`, `Order[]`. Cascade при удалении пользователя. Заказы могут ссылаться на адрес через `Order.userAddressId`.

---

### CartItem

Позиция в корзине: товар (или вариант товара) и количество.

- **Поля:** `id`, `cartId`, `productId`, `productVariantId` (nullable — если товар с вариантами), `quantity`, `addedAt`.
- **Уникально:** `(cartId, productId)` без варианта; при вариантах — `(cartId, productVariantId)` или комбинация по правилу проекта.
- **Связи:** `Cart`, `Product`, `ProductVariant?`. Cascade при удалении корзины или товара; при удалении варианта — позиция удаляется или привязывается к productId по правилу.

---

### Order

Заказ: сумма, оплата (ЮKassa — см. Payment), доставка.

- **Поля:** `id`, `userId` (nullable при гостевом заказе), `guestEmail`, `guestPhone` (обязательны при `userId` = null), `userAddressId` (nullable — выбранный сохранённый адрес при авторизованном заказе), `assignedToId` (nullable — менеджер, ответственный за заказ в админке), `status`, `totalAmount`, `promoCodeId` (nullable), `discountAmount`, `paymentMethod`, `deliveryOptionId`, `deliveryPrice`, `deliveryDaysMin`, `deliveryDaysMax` (снимок на момент заказа), `shippingAddress` (JSON), `clientComment` (nullable — пожелания клиента по доставке), `adminNote` (nullable — внутренняя заметка менеджера в админке), `cancelReason` (nullable — причина отмены при status = cancelled), `cancelledAt` (nullable), `paidAt`, `shippedAt`, `trackingNumber`, `createdAt`, `updatedAt`.
- **Статусы:** `pending` | `paid` | `processing` | `shipped` | `delivered` | `cancelled`.
- **Связи:** `User?`, `UserAddress?`, `AssignedTo?` (User — менеджер), `OrderItem[]`, `OrderStatusHistory[]`, `PromoCode?`, `DeliveryOption?`, `Payment[]`, `Refund[]`, `ReturnRequest[]`. При удалении пользователя в заказах `userId` и `assignedToId` обнуляются (SET NULL); при удалении адреса `userAddressId` обнуляется (SET NULL), снимок в `shippingAddress` сохраняется. Заказы сохраняются.

---

### OrderStatusHistory

История смены статуса заказа: когда и в какой статус переводили (для трекера «где мой заказ» и разбора в админке).

- **Поля:** `id`, `orderId`, `status`, `userId` (nullable — система или смена после удаления пользователя), `createdAt`.
- **Связи:** `Order`, `User?`. Cascade при удалении заказа; при удалении пользователя `userId` обнуляется (SET NULL). Запись создаётся при каждом изменении `Order.status`.

---

### OrderItem

Позиция заказа: товар (или вариант товара), количество, цена на момент заказа.

- **Поля:** `id`, `orderId`, `productId`, `productVariantId` (nullable — если заказан вариант), `quantity`, `price`.
- **Связи:** `Order`, `Product`, `ProductVariant?`. Cascade для заказа, Restrict для товара/варианта.

---

### Payment

Платёжные транзакции (ЮKassa). Один заказ может иметь несколько попыток оплаты; `paidAt` в Order выставляется при первой успешной.

- **Поля:** `id`, `orderId`, `externalId` (id платежа в ЮKassa), `amount`, `status` (`pending` | `succeeded` | `failed` | `refunded`), `paymentMethod`, `payload` (JSON ответа/вебхука), `createdAt`, `updatedAt`.
- **Связи:** `Order`, `Refund[]`. Cascade при удалении заказа.

---

### Refund

Возврат средств по заказу: учёт частичных и множественных возвратов, причина. Опционально для MVP — минимальный сценарий покрывается статусом `refunded` у Payment и полем `payload`.

- **Поля:** `id`, `orderId`, `paymentId` (nullable — к какому платежу относится возврат), `amount`, `reason` (nullable — причина возврата), `status` (`pending` | `completed` | `failed`), `externalId` (nullable — id возврата в ЮKassa), `createdAt`, `updatedAt`.
- **Связи:** `Order`, `Payment?`. Cascade при удалении заказа; при удалении платежа `paymentId` обнуляется (SET NULL). Восстановление остатков товара при возврате — по бизнес-логике (см. business-rules.md).

---

### ReturnRequest

Заявка клиента на возврат по заказу до оформления Refund: клиент подаёт заявку, менеджер одобряет/отклоняет и при одобрении создаёт Refund. Опционально для MVP — можно обходиться прямым созданием Refund в админке.

- **Поля:** `id`, `orderId`, `userId` (nullable — для гостевого заказа), `reason` (текст от клиента), `status` (`pending` | `approved` | `rejected`), `adminNote` (nullable — комментарий менеджера), `createdAt`, `updatedAt`.
- **Связи:** `Order`, `User?`. Cascade при удалении заказа; при удалении пользователя `userId` обнуляется (SET NULL). При одобрении заявки создаётся запись Refund по бизнес-логике.

---

### Review

Отзыв на товар с рейтингом. Модерация: отзыв публикуется только после одобрения.

- **Поля:** `id`, `productId`, `userId`, `rating` (1–5), `title`, `comment`, `images` (JSON), `verifiedPurchase`, `status`, `moderatorNote` (nullable — внутренний комментарий модератора в админке, не показывается клиенту), `createdAt`, `updatedAt`.
- **Статусы:** `pending` (по умолчанию) | `approved` | `rejected`. В каталоге показываются только `approved`.
- **Связи:** `Product`, `User`. Cascade при удалении товара или пользователя.

---

### Wishlist

Избранное: пользователь ↔ товар.

- **Поля:** `id`, `userId`, `productId`, `createdAt`.
- **Уникально:** `(userId, productId)`.
- **Связи:** `User`, `Product`. Cascade при удалении пользователя или товара.

---

### NewsletterSubscriber

Подписка на рассылку (новости, акции): email без обязательной регистрации.

- **Поля:** `id`, `email` (unique), `isActive` (default true), `subscribedAt`, `unsubscribedAt` (nullable), `createdAt`, `updatedAt`.
- **Связи:** нет. Отдельная таблица; при желании можно связать с User по email для отображения «подписан» в профиле.

---

### PromoCode

Промокод: скидка по коду (процент или фикс), лимиты и срок действия.

- **Поля:** `id`, `code` (unique), `type` (`percent` | `fixed`), `value`, `minOrderAmount`, `validFrom`, `validTo`, `usageLimit`, `usedCount`, `maxUsesPerUser` (nullable — макс. использований одним пользователем; null = без лимита), `isActive` (default true), `createdAt`, `updatedAt`.
- **Связи:** `Order[]`. При удалении промокода заказы сохраняют сохранённую скидку (promoCodeId nullable). Учёт использований на пользователя — по Order.userId (гостевые заказы не учитываются в лимите на user).

---

### Page

Статические страницы (О нас, Доставка и оплата, Контакты и т.д.), правятся в админке.

- **Поля:** `id`, `slug` (unique), `title`, `body` (HTML или Markdown), `metaTitle`, `metaDescription`, `isPublished` (default true), `sortOrder`, `createdAt`, `updatedAt`.
- **Связи:** нет.

---

### Site (синглтон)

Название магазина и метаданные сайта: всё, что управляется из панели управления (шапка, подвал, SEO, соцсети). Обычно одна запись (id = 1) или единственная в таблице.

- **Поля:** `id`, `name` (название магазина), `tagline` (слоган или краткое описание), `metaTitle`, `metaDescription`, `logo` (URL), `favicon` (URL), `ogImage` (URL для Open Graph / соцсети), `contactEmail`, `contactPhone`, `address` (текст или JSON: город, улица и т.д.), `createdAt`, `updatedAt`.
- **Использование:** публичный API отдаёт эти поля для шапки/подвала и тегов `<title>`, `<meta name="description">`, `<meta property="og:...">`; админка — форма «Настройки магазина» для редактирования.

---

### Settings

Прочие настройки магазина (админка): ключ–значение. То, что не вошло в Site (валюта, лимиты, списки способов оплаты/доставки как JSON и т.д.).

- **Поля:** `id`, `key` (unique), `value` (текст или JSON), `updatedAt`.
- **Примеры ключей:** `currency` (например `RUB`), `min_order_amount`, `payment_methods` (JSON), `delivery_options_default`.

---

### DeliveryOption

Способы доставки: название, цена, срок (для выбора при оформлении заказа).

- **Поля:** `id`, `name`, `slug` (unique), `price`, `daysMin`, `daysMax`, `description`, `isActive` (default true), `sortOrder`, `createdAt`, `updatedAt`.
- **Связи:** `Order[]` (Order.deliveryOptionId + снимок цены/сроков в полях заказа). При удалении способа доставки в заказах `deliveryOptionId` обнуляется (SET NULL), снимок в полях заказа сохраняется.

---

### ImportJob

Результат одного запуска импорта товаров (XLS/CSV): кто загрузил, сколько создано/обновлено/ошибок.

- **Поля:** `id`, `userId`, `filename`, `format` (`xls` | `xlsx` | `csv`), `totalRows`, `createdCount`, `updatedCount`, `errorCount`, `errors` (JSON — массив объектов `{ row, message }` для строк с ошибками), `status` (`processing` | `completed` | `failed`), `createdAt`.
- **Связи:** `User`. При удалении пользователя `userId` обнуляется (SET NULL), запись сохраняется для аудита.

---

### AuditLog

Лог действий в админке: кто, когда, какую сущность изменил (безопасность и разбор инцидентов).

- **Поля:** `id`, `userId` (nullable — системные действия или после удаления пользователя), `entityType` (например `"Product"`, `"Order"`), `entityId`, `action` (`create` | `update` | `delete`), `changes` (JSON, опционально), `ip`, `createdAt`.
- **Связи:** `User?` (при удалении пользователя в логе `userId` обнуляется — записи сохраняются).
