# 15. Модульные тесты на Go с testing и testify

В `mathx` проверяются арифметические операции, в `stringsx` — работа со строками UTF-8. В тестах `service` поиск по email выполняет `stubRepo` на основе `map`.

[Данные покрытия](coverage.out) и [HTML-отчёт](coverage.html) можно пересобрать командами ниже. Для просмотра скачайте HTML и откройте его в браузере.

## Тесты и покрытие

Go 1.26 и PowerShell.

```powershell
go test -count=1 -v ./...
go test -cover "-coverprofile=coverage.out" ./...
go tool cover "-func=coverage.out"
go tool cover "-html=coverage.out" -o coverage.html
Start-Process coverage.html
go test "-bench=." -benchmem ./internal/mathx
```

[Отчёт](../../reports/word/pz15.docx)

[Снимки экрана](screenshots/)
