# 10. JWT, ротация токенов и контроль доступа

У пользователя `user@example.com` идентификатор 2, у администратора `admin@example.com` — 1. Токен доступа действует 15 минут. Обновить его можно в течение 7 дней с помощью одноразового refresh-токена. Список отозванных токенов хранится в памяти до перезапуска сервера.

## Запуск

Go 1.26 и PowerShell.

```powershell
$env:JWT_SECRET = [guid]::NewGuid().ToString('N')
$env:ADMIN_PASSWORD = [guid]::NewGuid().ToString('N')
$env:USER_PASSWORD = [guid]::NewGuid().ToString('N')
$env:PORT = '8080'
go build -o auth.exe ./cmd/api
$server = Start-Process .\auth.exe -PassThru -WindowStyle Hidden
```

## Вход и обновление токена

В том же окне войдите как обычный пользователь. Запрос к `/admin/stats` вернёт 403. Для проверки доступа администратора используйте `admin@example.com` и `$env:ADMIN_PASSWORD`. Лимит входа — пять попыток за пять минут с одного IP.

```powershell
$api = 'http://127.0.0.1:8080/api/v1'
$body = @{email="user@example.com";password=$env:USER_PASSWORD} | ConvertTo-Json
$pair = Invoke-RestMethod "$api/login" -Method Post -ContentType application/json -Body $body
$h = @{Authorization="Bearer $($pair.access)"}
Invoke-RestMethod "$api/me" -Headers $h
Invoke-RestMethod "$api/users/2" -Headers $h
Invoke-WebRequest "$api/admin/stats" -Headers $h # 403 для user
$r = @{refresh=$pair.refresh} | ConvertTo-Json
$new = Invoke-RestMethod "$api/refresh" -Method Post -ContentType application/json -Body $r
```

При повторном запросе с тем же `$r` сервер вернёт 401. Для остановки выполните `Stop-Process -Id $server.Id`.

## Тесты

```powershell
go test -count=1 ./...
```

[Отчёт](../../reports/word/pz10.docx)

[Снимки экрана](screenshots/)
