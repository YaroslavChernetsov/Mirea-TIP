# 3. HTTP-сервер для задач на net/http

Список задач хранится в памяти. Сервер принимает названия от 3 до 140 символов. Через `PATCH` можно изменить только поле `done`. При остановке по Ctrl+C сервер ждёт завершения запросов до 5 секунд.

## Запуск

Go 1.26 и PowerShell.

```powershell
$env:PORT = '8080'
go run ./cmd/server
```

## Запросы

Запросы рассчитаны на пустой список. [Восемь примеров с кодами ответов](requests.md) приведены отдельно. В Makefile есть цели `run`, `build` и `test`.

```powershell
curl.exe -i "http://127.0.0.1:8080/health"
Invoke-RestMethod 'http://127.0.0.1:8080/tasks' -Method Post -ContentType application/json -Body '{"title":"Learn Go"}'
curl.exe -i "http://127.0.0.1:8080/tasks?q=learn"
curl.exe -i "http://127.0.0.1:8080/tasks/1"
Invoke-RestMethod 'http://127.0.0.1:8080/tasks/1' -Method Patch -ContentType application/json -Body '{"done":true}'
curl.exe -i "http://127.0.0.1:8080/tasks"
curl.exe -i "http://127.0.0.1:8080/tasks/1" -X DELETE
curl.exe -i "http://127.0.0.1:8080/tasks/1"
```

## Тесты

```powershell
go test -count=1 ./...
```

[Отчёт](../../reports/word/pz03.docx)

[Снимки экрана](screenshots/)
