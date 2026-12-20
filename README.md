# Технологии индустриального программирования

РТУ МИРЭА, 2026/2027 учебный год

Студент Шмелев Артём

16 практических работ на Go. В каждом каталоге есть код, тесты, примеры запросов и скриншоты.

| № | Тема практической работы | Исходный код | Отчёт |
|---|---|---|---|
| 1 | Настройка Go и первый HTTP-сервис | [pr1](practises/pr1/) | [DOCX](reports/word/pz01.docx) |
| 2 | Структура Go-проекта и журнал запросов | [pr2](practises/pr2/) | [DOCX](reports/word/pz02.docx) |
| 3 | HTTP-сервер для задач на net/http | [pr3](practises/pr3/) | [DOCX](reports/word/pz03.docx) |
| 4 | CRUD-сервис задач с маршрутизатором chi | [pr4](practises/pr4/) | [DOCX](reports/word/pz04.docx) |
| 5 | PostgreSQL и пул соединений database/sql | [pr5](practises/pr5/) | [DOCX](reports/word/pz05.docx) |
| 6 | Связи моделей в GORM | [pr6](practises/pr6/) | [DOCX](reports/word/pz06.docx) |
| 7 | Кэширование в Redis и время жизни ключей | [pr7](practises/pr7/) | [DOCX](reports/word/pz07.docx) |
| 8 | CRUD и поиск заметок в MongoDB | [pr8](practises/pr8/) | [DOCX](reports/word/pz08.docx) |
| 9 | Регистрация и проверка пароля с bcrypt | [pr9](practises/pr9/) | [DOCX](reports/word/pz09.docx) |
| 10 | JWT, ротация токенов и контроль доступа | [pr10](practises/pr10/) | [DOCX](reports/word/pz10.docx) |
| 11 | Проектирование REST API для заметок | [pr11](practises/pr11/) | [DOCX](reports/word/pz11.docx) |
| 12 | Генерация Swagger и проверка API | [pr12](practises/pr12/) | [DOCX](reports/word/pz12.docx) |
| 13 | Профилирование Go-приложения с pprof | [pr13](practises/pr13/) | [DOCX](reports/word/pz13.docx) |
| 14 | Оптимизация SQL-запросов и пула соединений | [pr14](practises/pr14/) | [DOCX](reports/word/pz14.docx) |
| 15 | Модульные тесты на Go с testing и testify | [pr15](practises/pr15/) | [DOCX](reports/word/pz15.docx) |
| 16 | Интеграционное тестирование Notes API в Docker | [pr16](practises/pr16/) | [DOCX](reports/word/pz16.docx) |

## Запуск

У каждой работы свой `go.mod`. Для первой работы на Windows с Go 1.26 и PowerShell достаточно выполнить

```powershell
cd practises/pr1
go run ./cmd/server
```

Сервер отвечает на [GET /hello](http://127.0.0.1:8080/hello). Запросы выполняйте во втором окне PowerShell. Чтобы остановить сервер, нажмите Ctrl+C в первом окне.

В работах №5–9, №14 и №16 базы данных запускаются через Docker Compose. Переменные окружения для подключения указаны в каждом README.

## Сборка и тесты

В каталоге выбранного модуля выполните

```powershell
go vet ./...
go build ./...
go test -count=1 ./...
go test -race -count=1 ./...
```

Для `-race` на Windows нужен GCC с поддержкой MinGW-w64. Тесты с хранилищем в №5, №7, №8 и №16 требуют соответственно `TEST_DATABASE_URL`, `REDIS_ADDR`, `MONGO_URI` и `DB_DSN`.

[GitHub Actions](https://github.com/Dilvi/Mirea-TIP/actions/workflows/integration.yml) запускает проверки №8 с MongoDB и №16 с PostgreSQL.
