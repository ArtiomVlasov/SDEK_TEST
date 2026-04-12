# Wishlist API

REST API сервис на Go для работы с вишлистами: регистрация пользователей, приватные CRUD-операции для вишлистов и подарков, публичный доступ по токену и бронирование подарков без авторизации.

## Что умеет сервис

- встроенный легкий web UI на главной странице `/`
- регистрация и логин по `email` и `password`
- JWT-авторизация для приватных эндпоинтов
- CRUD для вишлистов
- CRUD для позиций подарков внутри вишлиста
- публичный просмотр вишлиста по токену
- бронирование подарка по публичной ссылке
- health/readiness проверки
- OpenAPI-документация

## Стек

- Go 1.25
- PostgreSQL 16
- Chi
- pgx
- Docker Compose

## Запуск

Проект запускается одной командой:

```bash
docker-compose up --build
```

Сервис будет доступен на `http://localhost:8080`.

После старта можно открыть браузер и перейти на `http://localhost:8080` — там доступен встроенный UI для всех основных операций.

## Переменные окружения

Пример окружения лежит в [.env.example](.env.example).

Основные переменные:

- `HTTP_PORT` — порт API
- `DATABASE_URL` — строка подключения к PostgreSQL
- `AUTH_JWT_SECRET` — секрет для подписи JWT
- `AUTH_TOKEN_TTL` — время жизни access token
- `MIGRATIONS_DIR` — каталог с SQL-миграциями

## Документация API

OpenAPI-спецификация доступна:

- в репозитории: [internal/apidocs/openapi.yaml](internal/apidocs/openapi.yaml)
- у запущенного сервиса: `GET /docs/openapi.yaml`

Файл можно открыть в Swagger Editor или импортировать в любой Swagger/OpenAPI viewer.

## Основные эндпоинты

### Авторизация

- `POST /auth/register`
- `POST /auth/login`
- `GET /me`

### Вишлисты

- `POST /wishlists`
- `GET /wishlists`
- `GET /wishlists/{wishlistID}`
- `PUT /wishlists/{wishlistID}`
- `DELETE /wishlists/{wishlistID}`

### Подарки

- `POST /wishlists/{wishlistID}/items`
- `GET /wishlists/{wishlistID}/items`
- `GET /wishlists/{wishlistID}/items/{itemID}`
- `PUT /wishlists/{wishlistID}/items/{itemID}`
- `DELETE /wishlists/{wishlistID}/items/{itemID}`

### Публичный доступ

- `GET /public/wishlists/{publicToken}`
- `POST /public/wishlists/{publicToken}/items/{itemID}/reserve`

## Примеры запросов

### 1. Регистрация

```bash
curl -X POST http://localhost:8080/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "user@example.com",
    "password": "secret123"
  }'
```

### 2. Логин

```bash
curl -X POST http://localhost:8080/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "user@example.com",
    "password": "secret123"
  }'
```

В ответе придет JWT. Для примеров ниже используем:

```bash
export TOKEN="your-jwt-token"
```

### 3. Создание вишлиста

```bash
curl -X POST http://localhost:8080/wishlists \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "event_name": "Birthday",
    "description": "Birthday wishlist",
    "event_date": "2026-12-20"
  }'
```

### 4. Получение списка вишлистов

```bash
curl http://localhost:8080/wishlists \
  -H "Authorization: Bearer $TOKEN"
```

### 5. Создание подарка в вишлисте

```bash
curl -X POST http://localhost:8080/wishlists/1/items \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Lego Millennium Falcon",
    "description": "Big collector set",
    "product_url": "https://example.com/lego",
    "priority": 5
  }'
```

### 6. Получение подарков вишлиста

```bash
curl http://localhost:8080/wishlists/1/items \
  -H "Authorization: Bearer $TOKEN"
```

### 7. Публичный просмотр вишлиста

Токен `public_token` возвращается владельцу вишлиста в ответе API.

```bash
curl http://localhost:8080/public/wishlists/<public_token>
```

### 8. Бронирование подарка

```bash
curl -X POST http://localhost:8080/public/wishlists/<public_token>/items/1/reserve
```

Если подарок уже забронирован, сервис вернет `409 Conflict`.

## Формат ошибок

Ошибки возвращаются в JSON:

```json
{
  "error": "message"
}
```

## Тесты

Запуск unit-тестов:

```bash
GOCACHE=/tmp/go-build go test ./...
```

Тестами покрыты ключевые бизнес-сценарии:

- регистрация и логин
- создание вишлиста
- валидация позиций подарков
- публичное бронирование подарка

## Особенности реализации

- пароли хранятся только в виде bcrypt-хэша
- приватные операции ограничены владельцем данных
- публичный доступ работает через `public_token`
- бронирование подарка реализовано транзакционно, чтобы избежать двойного резерва при гонке запросов
- миграции применяются автоматически при старте приложения
