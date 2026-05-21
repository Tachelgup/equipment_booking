# Equipment Booking

Веб-приложение для бронирования оборудования. Пользователь может смотреть каталог, создавать и отменять свои брони. Администратор может управлять оборудованием, категориями, бронями и ролями пользователей.

## Возможности

- регистрация, вход и выход;
- cookie-сессии с хранением сессий в PostgreSQL;
- роли `user` и `admin`;
- каталог оборудования;
- создание, редактирование, смена статуса и деактивация оборудования;
- категории оборудования;
- бронирование оборудования с проверкой пересечения по времени;
- отмена броней пользователем и администратором;
- админские списки пользователей и броней;
- flash-сообщения после действий;
- фильтры и пагинация в списках броней;
- миграции и seed-данные.

## Стек

- Go 1.25
- PostgreSQL 16
- chi router
- pgx
- golang-migrate
- bcrypt
- HTML templates + Bootstrap
- Docker Compose

## Быстрый запуск через Docker

```powershell
docker compose up --build
```

После запуска приложение будет доступно:

```text
http://localhost:8080
```

Docker Compose поднимает:

- `db` - PostgreSQL;
- `migrate` - применяет миграции;
- `seed` - добавляет тестовые данные;
- `app` - запускает веб-приложение.

Остановить контейнеры:

```powershell
docker compose down
```

Если нужно удалить данные PostgreSQL и начать с чистой базы:

```powershell
docker compose down -v
```

## Тестовый администратор

Seed создает администратора:

```text
Email: admin@test.com
Password: password
```

## Локальный запуск без полного Docker Compose

Можно поднять только базу:

```powershell
docker compose up -d db
```

Затем применить миграции:

```powershell
go run ./cmd/migrate up
```

Добавить seed-данные:

```powershell
go run ./cmd/seed
```

Запустить приложение:

```powershell
go run ./cmd/web
```

По умолчанию приложение использует такие настройки:

```text
APP_PORT=8080
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=equipment_booking
SESSION_SECRET=dev-secret-change-me
```

Пример переменных есть в `.env.example`. Само приложение `.env` автоматически не читает, поэтому переменные нужно задавать в окружении, если нужны значения не по умолчанию.

## Миграции

Применить все миграции:

```powershell
go run ./cmd/migrate up
```

Откатить одну миграцию:

```powershell
go run ./cmd/migrate down
```

Посмотреть текущую версию:

```powershell
go run ./cmd/migrate version
```

Применить или откатить конкретное количество шагов:

```powershell
go run ./cmd/migrate steps 1
go run ./cmd/migrate steps -1
```

## Seed

Seed-файлы лежат в папке `seed`.

Запуск:

```powershell
go run ./cmd/seed
```

Команда выполняет все `.sql` файлы из папки `seed` в алфавитном порядке.

## Тесты

```powershell
go test ./...
```

## Основные страницы

- `/` - главная;
- `/register` - регистрация;
- `/login` - вход;
- `/equipment` - каталог оборудования;
- `/my/bookings` - мои брони;
- `/profile` - профиль;
- `/admin/equipment` - управление оборудованием;
- `/admin/bookings` - все брони;
- `/admin/users` - пользователи и роли.

## Структура проекта

```text
cmd/
  web/        - запуск HTTP-сервера
  migrate/    - CLI для миграций
  seed/       - CLI для seed-данных
internal/
  auth/       - пароли и сессии
  config/     - конфигурация
  db/         - подключение к PostgreSQL
  dto/        - request DTO
  handler/    - HTTP handlers, templates renderer
  middleware/ - auth middleware
  models/     - доменные модели
  repository/ - SQL-слой
  service/    - бизнес-логика
  templates/  - HTML-шаблоны
  static/     - CSS
migrations/   - SQL-миграции
seed/         - SQL seed-данные
```

## Полезные сценарии проверки

1. Войти как `admin@test.com` / `password`.
2. Открыть `/admin/equipment` и создать категорию или оборудование.
3. Открыть `/equipment` и выбрать доступное оборудование.
4. Создать бронь на будущий период.
5. Проверить бронь в `/my/bookings`.
6. Попробовать создать пересекающуюся бронь на то же оборудование.
7. Отменить бронь.
8. Открыть `/admin/bookings` и проверить фильтры/пагинацию.
9. Открыть `/admin/users` и изменить роль другого пользователя.
