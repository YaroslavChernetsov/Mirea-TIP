# 9. Регистрация и проверка пароля с bcrypt

При регистрации сервер записывает в PostgreSQL хеш bcrypt. Стоимость вычисления задаёт `BCRYPT_COST` (от 10 до 14). Пароль должен содержать не менее 8 символов и занимать не более 72 байт. При запуске сервер применяет [миграцию](internal/repo/schema.sql).

## Запуск

Go 1.26, PowerShell и Docker Compose v2.

Если том PostgreSQL уже создан, задайте прежний `PGPASSWORD`. Случайный пароль подходит только для новой базы.

```powershell
if (!$env:PGPASSWORD) { $env:PGPASSWORD = [guid]::NewGuid().ToString('N') }
docker compose up -d --wait
$env:DB_DSN = "postgres://lab:$($env:PGPASSWORD)@127.0.0.1:55409/p9?sslmode=disable"
$env:BCRYPT_COST = '12'
$env:APP_ADDR = '127.0.0.1:8080'
go run ./cmd/api
```

## Запросы

Повторная регистрация с тем же email вернёт HTTP 409, вход с неправильным паролем — 401. При успешном входе сервер возвращает данные пользователя без хеша.

```powershell
$p = [guid]::NewGuid().ToString('N')
$body = @{email='user@example.com'; password=$p} | ConvertTo-Json
Invoke-RestMethod http://127.0.0.1:8080/auth/register -Method Post -ContentType application/json -Body $body
Invoke-RestMethod http://127.0.0.1:8080/auth/login -Method Post -ContentType application/json -Body $body
```

## Тесты

```powershell
go test -count=1 ./...
```

Остановите сервер сочетанием Ctrl+C и выполните `docker compose down`.

[Отчёт](../../reports/word/pz09.docx)

[Снимки экрана](screenshots/)
