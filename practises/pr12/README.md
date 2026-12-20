# 12. Генерация Swagger и проверка API

[Спецификация Swagger 2.0](api/swagger.yaml) собирается из аннотаций Go. Первые две команды обновляют документацию. Их также можно выполнить через `make docs`.

## Запуск

Go 1.26 и PowerShell.

```powershell
go run github.com/swaggo/swag/cmd/swag@v1.16.6 init -g main.go -d "cmd/api,internal/core,internal/http/handlers" --parseInternal -o docs
go run ./cmd/export
$env:APP_ADDR = '127.0.0.1:8080'
go run ./cmd/api
```

## Swagger UI и HTTP-запросы

В [Swagger UI](http://127.0.0.1:8080/docs) откройте POST для заметок, нажмите **Try it out**, затем **Execute**. Проверьте результат через GET. Если заметка уже создана, подставьте в команды ID из нового ответа на POST.

```powershell
Invoke-RestMethod 'http://127.0.0.1:8080/api/v1/notes' -Method Post -ContentType application/json -Body '{"title":"Plan","content":"Test"}'
curl.exe -i "http://127.0.0.1:8080/api/v1/notes?q=pl&page=1&limit=5"
curl.exe -i "http://127.0.0.1:8080/api/v1/notes/1"
Invoke-RestMethod 'http://127.0.0.1:8080/api/v1/notes/1' -Method Patch -ContentType application/json -Body '{"content":"Done"}'
curl.exe -i "http://127.0.0.1:8080/api/v1/notes/1" -X DELETE
```

Тест `TestSwagger` сверяет маршруты и коды ответов. Для проверки YAML установите `openapi-spec-validator` и выполните `python -m openapi_spec_validator api/swagger.yaml`.

## Тесты

```powershell
go test -count=1 ./...
```

[Отчёт](../../reports/word/pz12.docx)

[Снимки экрана](screenshots/)
