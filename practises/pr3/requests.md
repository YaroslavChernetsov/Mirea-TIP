# Проверка задач

После запуска пустого сервера выполните команды в PowerShell. Тело передаётся через стандартный ввод curl.exe.

200, status=ok

```powershell
curl.exe -i "http://127.0.0.1:8080/health"
```


201, id=1

```powershell
'{"title":"Learn Go"}' | curl.exe -i -X POST http://127.0.0.1:8080/tasks -H "Content-Type: application/json" --data-binary '@-'
```


200, один результат

```powershell
curl.exe -i "http://127.0.0.1:8080/tasks?q=learn"
```


200, задача 1

```powershell
curl.exe -i "http://127.0.0.1:8080/tasks/1"
```


200, done=true

```powershell
'{"done":true}' | curl.exe -i -X PATCH http://127.0.0.1:8080/tasks/1 -H "Content-Type: application/json" --data-binary '@-'
```


200, список

```powershell
curl.exe -i "http://127.0.0.1:8080/tasks"
```


204 без тела

```powershell
curl.exe -i "http://127.0.0.1:8080/tasks/1" -X DELETE
```


404, задача удалена

```powershell
curl.exe -i "http://127.0.0.1:8080/tasks/1"
```
