# Деплой GoShop на VPS

Краткая инструкция по развёртыванию бэкенда на VPS (Ubuntu/Debian). Рекомендуемый способ — Docker Compose.

---

## Требования к VPS

- **ОС:** Ubuntu 22.04 / Debian 12 (или аналог).
- **Ресурсы:** минимум 1 CPU, 1 GB RAM; для нагрузки — 2 CPU, 2 GB RAM.
- **Порты:** 80 (HTTP), 443 (HTTPS); при необходимости 22 (SSH).
- Установлены: **Docker** и **Docker Compose** (v2).

---

## 1. Подготовка сервера

```bash
# Подключение
ssh root@ВАШ_IP

# Обновление пакетов
apt update && apt upgrade -y

# Установка Docker (если ещё нет)
curl -fsSL https://get.docker.com | sh
systemctl enable docker && systemctl start docker

# Установка Docker Compose plugin
apt install -y docker-compose-plugin
docker compose version
```

Опционально: создать пользователя без root, настроить SSH-ключи, UFW (открыть 80, 443, 22).

---

## 2. Размещение проекта на VPS

**Вариант А: клонирование репозитория**

```bash
cd /opt
git clone https://github.com/ВАШ_ОРГ/goshop_server.git
cd goshop_server
```

**Вариант Б: загрузка архива**

Соберите архив на своей машине (`git archive` или zip), загрузите на VPS в `/opt/goshop_server` и распакуйте.

---

## 3. Конфигурация для production

Создайте файл с переменными окружения (не коммитить в git):

```bash
cd /opt/goshop_server
cp .env.example .env
nano .env
```

Заполните минимум:

```env
PORT=8080
DATABASE_URL=host=postgres user=postgres password=СИЛЬНЫЙ_ПАРОЛЬ_БД dbname=goshop port=5432 sslmode=disable
JWT_SECRET=длинная_случайная_строка_32_символа_и_больше
APP_URL=https://ваш-домен.ru
```

Для уведомлений о заказах и сброса пароля добавьте SMTP и/или Telegram (см. `.env.example`). Для ЮKassa — `YOOKASSA_*`.

Создайте `docker-compose.prod.yml` в корне проекта (или переопределите переменные в `.env` для Compose):

```yaml
# docker-compose.prod.yml — переопределения для production
services:
  app:
    env_file: .env
    restart: unless-stopped

  postgres:
    environment:
      POSTGRES_USER: postgres
      POSTGRES_PASSWORD: ${POSTGRES_PASSWORD:-смените_пароль}
      POSTGRES_DB: goshop
    volumes:
      - postgres_data:/var/lib/postgresql/data
    restart: unless-stopped

volumes:
  postgres_data:
```

В `.env` добавьте `POSTGRES_PASSWORD=...` и убедитесь, что в `DATABASE_URL` тот же пароль.

---

## 4. Запуск приложения

```bash
cd /opt/goshop_server
docker compose -f docker-compose.yml -f docker-compose.prod.yml up -d --build
docker compose ps
```

Проверка: `curl http://localhost:8080/api/health` (с сервера) или `http://ВАШ_IP:8080/api/health`.

Создание первого админа (после регистрации пользователя через API или вручную в БД):

```bash
docker compose exec app sh
# или подключитесь к PostgreSQL и выполните:
# UPDATE users SET role = 'admin' WHERE email = 'ваш@email.ru';
```

Либо через psql с хоста:

```bash
docker compose exec postgres psql -U postgres -d goshop -c "UPDATE users SET role = 'admin' WHERE email = 'admin@example.com';"
```

---

## 5. Nginx как reverse proxy и SSL

Установка Nginx и Certbot (Let's Encrypt):

```bash
apt install -y nginx certbot python3-certbot-nginx
```

Конфиг сайта (замените `your-domain.ru` и путь к проекту при необходимости):

```nginx
# /etc/nginx/sites-available/goshop
server {
    listen 80;
    server_name your-domain.ru;
    location / {
        proxy_pass http://127.0.0.1:8080;
        proxy_http_version 1.1;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }
}
```

Включите сайт и получите сертификат:

```bash
ln -s /etc/nginx/sites-available/goshop /etc/nginx/sites-enabled/
nginx -t && systemctl reload nginx
certbot --nginx -d your-domain.ru
```

После этого API доступен по `https://your-domain.ru` (порт 8080 наружу можно не открывать).

---

## 6. Обновление и откат

**Обновление до новой версии:**

```bash
cd /opt/goshop_server
git pull   # или загрузите новый код
docker compose -f docker-compose.yml -f docker-compose.prod.yml up -d --build
```

Миграции GORM применяются при старте приложения.

**Откат:** переключитесь на нужный коммит и пересоберите:

```bash
git checkout v1.0.0
docker compose -f docker-compose.yml -f docker-compose.prod.yml up -d --build
```

**Бэкап БД перед обновлением:**

```bash
docker compose exec postgres pg_dump -U postgres goshop > backup_$(date +%Y%m%d).sql
```

---

## 7. Полезные команды

| Действие | Команда |
|----------|---------|
| Логи приложения | `docker compose logs -f app` |
| Логи БД | `docker compose logs -f postgres` |
| Остановить | `docker compose down` |
| Запустить снова | `docker compose -f docker-compose.yml -f docker-compose.prod.yml up -d` |
| Пересобрать без кэша | `docker compose build --no-cache && docker compose up -d` |
| Подключиться к БД | `docker compose exec postgres psql -U postgres -d goshop` |

---

## Чек-лист перед production

- [ ] В `.env` заданы стойкие `JWT_SECRET` и пароль PostgreSQL.
- [ ] `APP_URL` и при необходимости `YOOKASSA_RETURN_URL` указывают на реальный домен.
- [ ] Настроен firewall (открыты 80, 443, 22; 8080 только с localhost или закрыт).
- [ ] Настроен Nginx + SSL (Let's Encrypt).
- [ ] Создан первый пользователь с ролью `admin`.
- [ ] В админке Site заданы контакты (email/телефон) для уведомлений о заказах.
