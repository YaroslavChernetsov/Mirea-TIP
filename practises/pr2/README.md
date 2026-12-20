# 2. Структура Go-проекта и журнал запросов

Сервер запускается из `cmd/myapp`. В `internal/app` находятся маршруты и обработчики, в `utils` — запись запросов в журнал и формирование JSON-ответов.

## Запуск

Go 1.26 и PowerShell.

```powershell
$env:PORT = '8080'
go run ./cmd/myapp
```

## Запросы

В ответе `/ping` и в журнале должен совпасть `X-Request-Id`. Если заголовок отсутствует, сервер создаёт идентификатор сам. Маршрут `/fail` возвращает HTTP 400 и JSON с полем `error`.

```powershell
curl.exe -i "http://127.0.0.1:8080/"
curl.exe -i "http://127.0.0.1:8080/ping" -H "X-Request-Id: demo-123"
curl.exe -i "http://127.0.0.1:8080/fail"
```

## Тесты

```powershell
go test -count=1 ./...
```

[Отчёт](../../reports/word/pz02.docx)

[Снимки экрана](screenshots/)
