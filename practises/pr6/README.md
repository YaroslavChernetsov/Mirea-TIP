# 6. Связи моделей в GORM

При запуске `AutoMigrate` создаёт таблицы `users`, `notes`, `tags` и `note_tags`. У заметки один автор и несколько тегов.

## Запуск

Go 1.26, PowerShell и Docker Compose v2.

Если том PostgreSQL уже создан, задайте прежний `PGPASSWORD`. Случайный пароль подходит только для новой базы.

```powershell
if (!$env:PGPASSWORD) { $env:PGPASSWORD = [guid]::NewGuid().ToString('N') }
docker compose up -d --wait
$env:DB_DSN = "postgres://lab:$($env:PGPASSWORD)@127.0.0.1:55406/p6?sslmode=disable"
$env:APP_ADDR = '127.0.0.1:8080'
go run ./cmd/server
```

## Запросы

В примере база пустая. При повторном запуске укажите другой email, подставьте ID нового автора в `userId` и ID созданной заметки в URL. Команду `docker compose exec` выполните в окне с заданным `PGPASSWORD`.

```powershell
Invoke-RestMethod 'http://127.0.0.1:8080/users' -Method Post -ContentType application/json -Body '{"name":"Alina","email":"alina@example.org"}'
Invoke-RestMethod 'http://127.0.0.1:8080/notes' -Method Post -ContentType application/json -Body '{"userId":1,"title":"ORM","content":"Test","tags":["go","gorm"]}'
curl.exe -i "http://127.0.0.1:8080/notes/1"
docker compose exec -T db psql -U lab -d p6 -c "\d note_tags"
```

## Тесты

```powershell
go test -count=1 ./...
```

Остановите сервер сочетанием Ctrl+C и выполните `docker compose down`.

[Отчёт](../../reports/word/pz06.docx)

[Снимки экрана](screenshots/)
