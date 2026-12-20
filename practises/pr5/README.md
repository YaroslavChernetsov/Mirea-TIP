# 5. PostgreSQL и пул соединений database/sql

При каждом запуске программа добавляет три задачи в базу `todo`. Затем восемь горутин выполняют по 100 чтений для каждого размера пула (1, 4 и 8 соединений). В консоль выводятся время чтения и число ожиданий свободного соединения.

## Запуск

Go 1.26, PowerShell и Docker Compose v2.

Если том PostgreSQL уже создан, задайте прежний `PGPASSWORD`. Случайный пароль подходит только для новой базы.

```powershell
if (!$env:PGPASSWORD) { $env:PGPASSWORD = [guid]::NewGuid().ToString('N') }
docker compose up -d --wait
$env:DATABASE_URL = "postgres://lab:$($env:PGPASSWORD)@127.0.0.1:55405/todo?sslmode=disable"
docker compose exec -T db psql -U lab -d todo -c "SELECT version()"
Get-Content schema.sql -Raw | docker compose exec -T db psql -U lab -d todo -v ON_ERROR_STOP=1
$env:TEST_DATABASE_URL = $env:DATABASE_URL
go run .
```

## Содержимое базы

После завершения программы проверьте содержимое таблицы в том же окне. Для теста отката транзакции оставьте `TEST_DATABASE_URL` подключённым к тестовой базе с созданной схемой.

```powershell
docker compose exec -T db psql -U lab -d todo -c "SELECT * FROM tasks ORDER BY id"
```

## Тесты

```powershell
go test -count=1 ./...
```

После завершения работы выполните `docker compose down`.

[Отчёт](../../reports/word/pz05.docx)

[Снимки экрана](screenshots/)
