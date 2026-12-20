# 14. Оптимизация SQL-запросов и пула соединений

[Протокол измерений](results.txt) содержит планы запросов и результаты нагрузки на список заметок и чтение по ID. Замеры выполняются без кэша, чтобы каждый запрос доходил до PostgreSQL.

## Запуск

Go 1.26, PowerShell и Docker Compose v2.

Если том PostgreSQL уже создан, задайте прежний `PGPASSWORD`. Случайный пароль подходит только для новой базы.

Для замеров нужна пустая база с `pg_stat_statements`. Программа `cmd/lab` создаёт 50 000 записей, выполняет запросы до и после добавления индексов и сохраняет результаты в `local.log`. Если таблица `notes` уже заполнена, пропустите строку с `cmd/lab`.

```powershell
if (!$env:PGPASSWORD) { $env:PGPASSWORD = [guid]::NewGuid().ToString('N') }
docker compose up -d --wait
$env:DATABASE_URL = "postgres://lab:$($env:PGPASSWORD)@127.0.0.1:55414/p14?sslmode=disable"
go run ./cmd/lab | Tee-Object -FilePath local.log
$env:APP_ADDR = '127.0.0.1:8080'
go run ./cmd/api
```

## Чтение заметок

После замеров сравните страницы с `offset` и с курсором из `after` и `time`. Сервер принимает оба префикса, `/notes` и `/api/v1/notes`.

```powershell
curl.exe -i "http://127.0.0.1:8080/notes?offset=30000"
curl.exe -i "http://127.0.0.1:8080/notes?after=20001&time=2026-01-01T01:06:40Z"
curl.exe -i "http://127.0.0.1:8080/notes/19000"
```

## Тесты

```powershell
go test -count=1 ./...
```

Остановите сервер сочетанием Ctrl+C и выполните `docker compose down`.

[Отчёт](../../reports/word/pz14.docx)

[Снимки экрана](screenshots/)
