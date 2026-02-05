# go-archeticture

Пример высоконагруженного Go-приложения: слоистая архитектура, DI в main, graceful shutdown, **chi** router, pgx, Redis сессии, zap, golang-migrate.

## Стек

-   **Go 1.22+**, modules
-   **chi** — HTTP router (группы, под-роутеры, middleware)
-   **pgx/v5** — Postgres
-   **go-redis v9** — Redis (сессии)
-   **zap** — логирование
-   **godotenv** — .env
-   **golang-migrate** — миграции

## Дерево проекта

```
.
├── cmd/
│   └── api/
│       └── main.go          # Точка входа. Сборка DI: config → logger → db/redis → services → http-server.
│
├── internal/
│   ├── app/
│   │   ├── app.go          # Композиция приложения: зависимости, жизненный цикл (Start/Stop), wiring.
│   │   └── shutdown.go     # Graceful shutdown: context cancel, http.Server.Shutdown, закрытие pool/redis.
│   │
│   ├── config/
│   │   ├── config.go       # Структуры конфига + загрузка из env/файла. Валидация обязательна.
│   │   └── defaults.go     # Значения по умолчанию, если допустимо.
│   │
│   ├── log/
│   │   ├── logger.go       # Инициализация логгера + интерфейс (минимум методов).
│   │   └── http_middleware.go  # Access log / request id / recovery (если нужно).
│   │
│   ├── infrastructure/
│   │   ├── postgres/
│   │   │   ├── pool.go     # pgxpool: создание, ping, настройки, закрытие.
│   │   │   └── tx.go      # Хелперы для транзакций (ctx-aware), без "магии".
│   │   ├── redis/
│   │   │   ├── client.go   # Redis client: создание, ping, таймауты, закрытие.
│   │   │   └── keyspace.go # Нейминг ключей/префиксы/TTL политики.
│   │   └── migrations/
│   │       ├── runner.go   # Запуск миграций при старте (опционально) и/или отдельной командой.
│   │       └── README.md   # Как применять миграции в dev/prod.
│   │
│   ├── domain/
│   │   ├── user/
│   │   │   ├── model.go      # Доменные модели (без привязки к HTTP/DB).
│   │   │   ├── service.go    # Бизнес-логика (use-cases): регистрация/логин/подтверждение и т.п.
│   │   │   └── repository.go # Интерфейс репозитория (порт); реализация в repository/*.
│   │   ├── auth/
│   │   │   ├── service.go  # Аутентификация: сессии сейчас, OAuth позже (через интерфейсы).
│   │   │   ├── session.go # Контракт SessionStore / SessionManager.
│   │   │   └── oauth.go    # Заготовка под OAuth-провайдеры (интерфейсы + модели токенов).
│   │   └── errors/
│   │       └── errors.go   # Доменные ошибки (sentinel/typed), маппинг на HTTP в transport.
│   │
│   ├── repository/
│   │   ├── postgres/
│   │   │   └── user_repo.go # Реализация domain/user/repository через pgxpool.
│   │   └── redis/
│   │       └── session_store.go # Реализация SessionStore через Redis (TTL, revocation).
│   │
│   ├── transport/
│   │   └── http/
│   │       ├── server.go   # net/http Server + таймауты + сборка DI → router.
│   │       ├── router.go   # chi: глобальные middleware, монтирование групп (routes/*).
│   │       ├── routes/     # Группы роутов по ресурсам (auth, users). Когда роутов много — по одному файлу на группу.
│   │       │   ├── auth.go
│   │       │   └── users.go
│   │       ├── middleware/
│   │       │   ├── request_id.go
│   │       │   ├── recover.go
│   │       │   ├── auth.go      # Достаёт сессию, кладёт user/claims в ctx.
│   │       │   └── limit.go    # Ограничение размера body (+ rate-limit при необходимости).
│   │       ├── handlers/
│   │       │   ├── health.go
│   │       │   ├── auth.go
│   │       │   └── users.go
│   │       ├── dto/            # Вход/выход JSON структуры (не доменные модели).
│   │       └── encode/
│   │           ├── json.go     # json.Decoder с лимитами, DisallowUnknownFields() по необходимости.
│   │           └── errors.go  # Единый формат ошибок API + маппинг доменных ошибок.
│   │
│   └── observability/
│       ├── metrics.go
│       └── tracing.go
│
├── migrations/
│   ├── 0001_init.up.sql
│   ├── 0001_init.down.sql
│
├── configs/
│   ├── local.yaml
│   └── example.yaml
│
├── deployments/
│   └── docker/
│       ├── Dockerfile
│       └── docker-compose.yaml
│
├── Makefile
├── go.mod
├── go.sum
└── README.md
```

## Когда что использовать

| Ситуация                                    | Где делать                                                                                                                                                                                  |
| ------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Валидация конфига, env override             | `internal/config`: Load + Validate, EnvOverride                                                                                                                                             |
| Таймауты БД/Redis, размер пула              | `internal/config` (YAML/env) + `infrastructure/*` при создании клиента                                                                                                                      |
| Бизнес-правила, use-case                    | `internal/domain/*/service.go`                                                                                                                                                              |
| Работа с БД/Redis                           | `internal/repository/*` (реализация интерфейсов из `domain/*/repository.go`)                                                                                                                |
| Маппинг доменной ошибки → HTTP status/body  | `internal/transport/http/encode/errors.go`                                                                                                                                                  |
| Нужна сессия / user в хендлере              | Middleware `Auth` кладёт user ID в context; `middleware.UserID(ctx)`                                                                                                                        |
| Защитить роут только для авторизованных     | `r.With(middleware.RequireAuth).Get("/me", h.Me)` в `routes/*.go`                                                                                                                           |
| Добавить новый ресурс (например `articles`) | Новый `domain/articles`, `repository/postgres/articles_repo`, `handlers/articles.go`, `routes/articles.go`; в `router.go` — `r.Route("/articles", routes.Articles(...))`                    |
| Много роутов на один префикс                | Группа в `routes/users.go` с несколькими r.Get/Post/Patch/Delete; при росте — разбить на `routes/users_me.go`, `routes/users_admin.go` или один файл с под-группами `r.Route("/{id}", ...)` |

## Масштабирование: много методов на одну «ручку» и много кода

### Несколько HTTP-методов на один путь (REST по ресурсу)

Один путь, разные методы — в chi регистрируются отдельными строками, группа остаётся в одном месте:

```go
// routes/users.go
func Users(userSvc *user.Service) func(chi.Router) {
	return func(r chi.Router) {
		h := handlers.NewUserHandlers(userSvc)
		r.Post("/register", h.Register)
		r.With(middleware.RequireAuth).Get("/me", h.Me)

		// Много операций на ресурс /users (пример расширения):
		// r.Get("/", h.List)                    // GET /users
		// r.Get("/{id}", h.GetByID)              // GET /users/123 — id := chi.URLParam(r, "id")
		// r.Patch("/{id}", h.Update)
		// r.Delete("/{id}", h.Delete)
		// Или вложенная группа с общим middleware:
		// r.Route("/{id}", func(r chi.Router) {
		//     r.Use(middleware.RequireAuth)
		//     r.Get("/", h.GetByID)
		//     r.Patch("/", h.Update)
		//     r.Delete("/", h.Delete)
		// })
	}
}
```

-   **Когда методов 2–5** — оставить один `routes/users.go` и один `handlers/users.go` с методами `List`, `GetByID`, `Update`, `Delete`.
-   **Когда файл handlers/users.go становится большим** — разбить по смыслу: например `handlers/users_me.go` (Me, UpdateProfile), `handlers/users_admin.go` (List, GetByID, Ban), но регистрация по-прежнему в одном `routes/users.go` или в нескольких `routes/users_me.go` и `routes/users_admin.go`, которые монтируются в router под одним префиксом:

```go
// router.go
r.Route("/users", func(r chi.Router) {
	r.Mount("/", routes.UsersPublic(userSvc))   // register, me
	r.Route("/admin", routes.UsersAdmin(...))   // требует роль admin
})
```

### Много кода: как расширять без хаоса

1. **Роуты** — один файл на префикс: `routes/auth.go`, `routes/users.go`, `routes/articles.go`. Если группа разрастается: `routes/users_public.go` и `routes/users_admin.go`, в `router.go` только `r.Route("/users", ...)` с вызовами этих функций.
2. **Хендлеры** — один файл на ресурс (`handlers/users.go`). При росте — разбить по действиям: `handlers/users_me.go`, `handlers/users_crud.go`; структура `UserHandlers` и зависимости общие, в `routes/users.go` передаётся один `*UserHandlers`.
3. **Параметры path** — всегда через `chi.URLParam(r, "id")`; парсинг и валидацию (например, id в int64) вынести в маленький helper или middleware, который кладёт значение в context.
4. **405 Method Not Allowed** — chi по умолчанию отдаёт 404 для неизвестного метода на известном пути; при необходимости обернуть группу в middleware, который по неизвестному методу отдаёт 405.

Итог: роуты и методы масштабируются за счёт групп chi (`Route`, `With`, `Mount`) и разбиения по файлам в `routes/` и `handlers/`, без раздувания одного файла.

## Запуск локально

1. Postgres и Redis (например `deployments/docker/docker-compose up -d` только postgres+redis).
2. Миграции: `make migrate-up` или `go run ./cmd/migrate`.
3. Конфиг: скопировать `configs/example.yaml` в `configs/local.yaml`, задать DSN и секреты (или через env: `POSTGRES_DSN`, `REDIS_ADDR`, `AUTH_SESSION_SECRET`).
4. API: `make run` или `go run ./cmd/api`.

## API (пример)

-   `GET /health` — health check (postgres, redis)
-   `GET /ready` — readiness
-   `POST /users/register` — `{"email":"...","password":"..."}`
-   `POST /auth/login` — логин, session в cookie
-   `POST /auth/logout` — выход
-   `GET /users/me` — текущий пользователь (нужна cookie сессии)

## Продакшен

-   Таймауты HTTP настроены в конфиге.
-   Graceful shutdown по SIGINT/SIGTERM.
-   Секреты через env или секрет-менеджер, не в репозитории.
-   Миграции — отдельным шагом деплоя (job/init-container).
