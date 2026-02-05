# Миграции

-   Используется [golang-migrate](https://github.com/golang-migrate/migrate).
-   Файлы: `migrations/*.up.sql` и `migrations/*.down.sql`.

## Локально (dev)

```bash
# Из корня проекта
export POSTGRES_DSN="postgres://user:pass@localhost:5432/dbname?sslmode=disable"
go run ./cmd/migrate/... up
# или через Makefile
make migrate-up
```

## Prod

-   Применять миграции отдельным шагом деплоя (job/init-container), не внутри основного процесса API.
-   Либо отдельный бинарник `cmd/migrate`, либо вызов `migrate -path ... -database "$POSTGRES_DSN" up`.

## Откат

```bash
make migrate-down
# или migrate -path ./migrations -database "$POSTGRES_DSN" down 1
```
