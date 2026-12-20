# 1. Настройка Go и первый HTTP-сервис

Сервер слушает порт `APP_PORT` (по умолчанию 8080). На каждый запрос к `/user` он создаёт новый UUID, а на `/health` возвращает текущее время в формате RFC 3339.

## Запуск

Go 1.26 и PowerShell.

```powershell
$env:APP_PORT = '8080'
go build -o helloapi.exe ./cmd/server
go run ./cmd/server
```

## Запросы

Выполните запросы во втором окне. Затем остановите `go run`, запустите `.\helloapi.exe` и повторите запросы. Значение `id` в ответе `/user` каждый раз меняется.

```powershell
curl.exe -i "http://127.0.0.1:8080/hello"
curl.exe -i "http://127.0.0.1:8080/user"
curl.exe -i "http://127.0.0.1:8080/health"
```

## Тесты

```powershell
go test -count=1 ./...
```

[Отчёт](../../reports/word/pz01.docx)

[Снимки экрана](screenshots/)
