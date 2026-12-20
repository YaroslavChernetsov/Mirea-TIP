# 11. Проектирование REST API для заметок

[Спецификация OpenAPI 3.0](api/openapi.yaml) описывает пять операций с заметками. Сервис проверяет названия и параметры пагинации. Репозиторий хранит заметки в памяти и выдаёт их по идентификатору.

## Запуск

Go 1.26 и PowerShell.

```powershell
$env:APP_ADDR = '127.0.0.1:8080'
go run ./cmd/api
```

## Запросы

Создайте заметку, найдите её по части названия и измените текст. Для следующих запросов вместо `1` подставьте ID из ответа на POST.

```powershell
Invoke-RestMethod 'http://127.0.0.1:8080/api/v1/notes' -Method Post -ContentType application/json -Body '{"title":"Plan","content":"Test"}'
curl.exe -i "http://127.0.0.1:8080/api/v1/notes?q=pl&page=1&limit=5"
curl.exe -i "http://127.0.0.1:8080/api/v1/notes/1"
Invoke-RestMethod 'http://127.0.0.1:8080/api/v1/notes/1' -Method Patch -ContentType application/json -Body '{"content":"Done"}'
curl.exe -i "http://127.0.0.1:8080/api/v1/notes/1" -X DELETE
```

## Тесты

```powershell
go test -count=1 ./...
```

[Отчёт](../../reports/word/pz11.docx)

[Снимки экрана](screenshots/)
