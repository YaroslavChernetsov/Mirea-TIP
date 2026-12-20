# 7. Кэширование в Redis и время жизни ключей

Сервер хранит значение в Redis 10 секунд. Пока ключ существует, `/get` возвращает значение, а `/ttl` — оставшееся время жизни.

## Запуск

Go 1.26, PowerShell и Docker Compose v2.

```powershell
docker compose up -d --wait
$env:REDIS_ADDR = '127.0.0.1:16387'
$env:APP_ADDR = '127.0.0.1:8080'
go run ./cmd/server
```

## Проверка TTL

Через 11 секунд повторный запрос `/get` вернёт HTTP 404. При заданном `REDIS_ADDR` тест дополнительно проверяет истечение срока жизни отдельного ключа.

```powershell
curl.exe -i "http://127.0.0.1:8080/set?key=test&value=hello"
curl.exe -i "http://127.0.0.1:8080/get?key=test"
curl.exe -i "http://127.0.0.1:8080/ttl?key=test"
Start-Sleep -Seconds 11
curl.exe -i "http://127.0.0.1:8080/get?key=test"
```

## Тесты

```powershell
go test -count=1 ./...
```

Остановите сервер сочетанием Ctrl+C и выполните `docker compose down`.

[Отчёт](../../reports/word/pz07.docx)

[Снимки экрана](screenshots/)
