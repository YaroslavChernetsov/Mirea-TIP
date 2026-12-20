# 16. Интеграционное тестирование Notes API в Docker

Тесты в `integration/` отправляют HTTP-запросы к Notes API и проверяют изменения в PostgreSQL. Каждый тест создаёт отдельную схему, дважды применяет миграцию и удаляет свою схему после завершения.

Для запуска через Compose нужна переменная `DB_DSN` с именем базы `notes_test`. Без неё эти тесты пропускаются. Тест с тегом `containers` запускает отдельный контейнер на свободном порту. [Результаты обоих запусков в CI](https://github.com/Dilvi/Mirea-TIP/actions/runs/48945986953).

## Запуск

Go 1.26, PowerShell и Docker Compose v2 (для `-race` на Windows также нужен GCC).

Контейнер Compose хранит данные в `tmpfs`. При остановке контейнера они удаляются.

```powershell
if (!$env:PGPASSWORD) { $env:PGPASSWORD = [guid]::NewGuid().ToString('N') }
docker compose up -d --wait
$env:DB_DSN = "postgres://lab:$($env:PGPASSWORD)@127.0.0.1:55416/notes_test?sslmode=disable"
go test -v -count=1 ./integration
go test -race -count=3 -shuffle=on ./integration
go test -count=1 -tags containers -run TestContainer -v ./integration
$env:APP_ADDR = '127.0.0.1:8080'
go run ./cmd/api
```

## Запросы к серверу

Для ручной проверки после тестов используйте `/api/v1/notes` или `/notes`. В примере первая запись получает ID 1. Если в базе уже есть заметки, укажите ID из ответа на POST.

```powershell
Invoke-RestMethod 'http://127.0.0.1:8080/api/v1/notes' -Method Post -ContentType application/json -Body '{"title":"Plan","content":"Test"}'
curl.exe -i "http://127.0.0.1:8080/api/v1/notes?q=pl&page=1&limit=5"
curl.exe -i "http://127.0.0.1:8080/api/v1/notes/1"
Invoke-RestMethod 'http://127.0.0.1:8080/api/v1/notes/1' -Method Patch -ContentType application/json -Body '{"content":"Done"}'
curl.exe -i "http://127.0.0.1:8080/api/v1/notes/1" -X DELETE
```

Остановите сервер сочетанием Ctrl+C и выполните `docker compose down`.

[Отчёт](../../reports/word/pz16.docx)

[Снимки экрана](screenshots/)
