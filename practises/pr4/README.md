# 4. CRUD-сервис задач с маршрутизатором chi

Маршруты `/api/tasks` и `/api/v1/tasks` работают с одним списком задач. Допустимая длина названия — от 3 до 100 символов.

По умолчанию задачи хранятся в памяти. Чтобы сохранить их между запусками, задайте `$env:TASK_FILE = "tasks.json"` перед `go run .`.

## Запуск

Go 1.26 и PowerShell.

```powershell
$env:PORT = '8080'
go run .
```

## Запросы

В примере первая задача получает ID 1. Если в файле уже есть задачи, подставьте ID из ответа на POST.

```powershell
curl.exe -i "http://127.0.0.1:8080/health"
Invoke-RestMethod 'http://127.0.0.1:8080/api/tasks' -Method Post -ContentType application/json -Body '{"title":"Learn Go"}'
curl.exe -i "http://127.0.0.1:8080/api/tasks?q=learn"
curl.exe -i "http://127.0.0.1:8080/api/tasks/1"
Invoke-RestMethod 'http://127.0.0.1:8080/api/tasks/1' -Method Put -ContentType application/json -Body '{"title":"Learn chi","done":true}'
curl.exe -i "http://127.0.0.1:8080/api/v1/tasks?done=true&page=1&limit=5"
curl.exe -i "http://127.0.0.1:8080/api/tasks/1" -X DELETE
curl.exe -i "http://127.0.0.1:8080/api/tasks/1"
```

## Тесты

```powershell
go test -count=1 ./...
```

[Отчёт](../../reports/word/pz04.docx)

[Снимки экрана](screenshots/)
