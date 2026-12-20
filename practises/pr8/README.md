# 8. CRUD и поиск заметок в MongoDB

Заметки хранятся в MongoDB в базе `pz8`. Для поиска по названию используется параметр `q`. Следующую страницу можно получить по смещению `skip` или через `?after=<id>` без `skip`.

## Запуск

Go 1.26, PowerShell и Docker Compose v2.

Docker Compose читает `.env`. Для Go настройки задаются в текущем сеансе PowerShell.

```powershell
if (!(Test-Path .env)) { Copy-Item .env.example .env }
docker compose up -d --wait
$env:MONGO_URI = 'mongodb://127.0.0.1:27088'
$env:MONGO_DB = 'pz8'
$env:APP_ADDR = '127.0.0.1:8080'
go run ./cmd/api
```

## Запросы

В ответ на POST сервер возвращает HTTP 201 и `id`. Повтор названия даёт 409, неверный формат ObjectID — 400. После изменения текста запрос `/stats` покажет число заметок и среднюю длину содержимого.

```powershell
$n = Invoke-RestMethod 'http://127.0.0.1:8080/api/v1/notes' -Method Post -ContentType application/json -Body '{"title":"Plan","content":"Test"}'
curl.exe -i "http://127.0.0.1:8080/api/v1/notes?q=pl&limit=5&skip=0"
curl.exe -i "http://127.0.0.1:8080/api/v1/notes/$($n.id)"
Invoke-RestMethod "http://127.0.0.1:8080/api/v1/notes/$($n.id)" -Method Patch -ContentType application/json -Body '{"content":"New text"}'
curl.exe -i "http://127.0.0.1:8080/api/v1/notes/stats"
docker compose exec -T mongo mongosh pz8 --quiet --eval "db.notes.find().toArray()"
curl.exe -i "http://127.0.0.1:8080/api/v1/notes/$($n.id)" -X DELETE
```

При заданном `MONGO_URI` тест `TestMongoPages` сравнивает два способа пагинации во временной базе. Посмотреть индексы и документы можно командой `go run ./cmd/inspect` в окне с `MONGO_URI` и `MONGO_DB`.

## Тесты

```powershell
go test -count=1 ./...
```

Остановите сервер сочетанием Ctrl+C и выполните `docker compose down`.

[Отчёт](../../reports/word/pz08.docx)

[Снимки экрана](screenshots/)
