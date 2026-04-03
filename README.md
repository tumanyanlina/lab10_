Лабораторная работа №10  
Веб-разработка: FastAPI (Python) vs Gin (Go)
Студент
ФИО: Туманян Лина Врежовна 
Группа: 220032-11
Вариант задания: 7 
Средней сложности: 1, 3, 7
Повышенной сложности: 1, 3
\## Описание проекта



Проект реализует взаимодействие между сервисами на Go и Python.

Go сервис предоставляет REST и gRPC API.

Python сервис взаимодействует с Go через HTTP и gRPC.

Rust используется как библиотека для вычислений.



\## Используемые технологии



\*\*Go:\*\*

\- Gin



\*\*Python:\*\*

\- FastAPI



\*\*Rust:\*\*

\- PyO3



\## Запуск сервера



```bash

cd src/go-service

go run main.go

```



Сервер запустится на `http://localhost:8080`



\## Примеры запросов (Windows PowerShell)



\*\*GET /ping\*\* — проверка доступности



```powershell

curl http://localhost:8080/ping

```

\*\*Ответ:\*\* `{"message":"pong"}`



\*\*GET /health\*\* — статус сервиса



```powershell

curl http://localhost:8080/health

```

\*\*Ответ:\*\* `{"status":"ok","time":"2026-04-02T23:42:04.8177148+03:00"}`



\*\*POST /user\*\* — отправка данных с валидацией



\*\*Успешный запрос:\*\*

```powershell

curl -X POST http://localhost:8080/user -H "Content-Type: application/json" -d "{\\"name\\":\\"Иван\\",\\"email\\":\\"ivan@example.com\\",\\"age\\":25}"

```

\*\*Ответ:\*\*

```json

{"status":"valid user","user":{"name":"Иван","email":"ivan@example.com","age":25}}

```



\*\*Ошибка валидации (возраст <18):\*\*

```powershell

curl -X POST http://localhost:8080/user -H "Content-Type: application/json" -d "{\\"name\\":\\"Иван\\",\\"email\\":\\"ivan@example.com\\",\\"age\\":16}"

```

\*\*Ответ:\*\*

```json

{"error":"Key: 'UserRequest.Age' Error:Field validation for 'Age' failed on the 'gte' tag"}

```



\*\*Ошибка валидации (неверный email):\*\*

```powershell

curl -X POST http://localhost:8080/user -H "Content-Type: application/json" -d "{\\"name\\":\\"Иван\\",\\"email\\":\\"не email\\",\\"age\\":25}"

```

\*\*Ответ:\*\*

```json

{"error":"Key: 'UserRequest.Email' Error:Field validation for 'Email' failed on the 'email' tag"}

```



\## Правила валидации



| Поле | Требования |

|------|-------------|

| `name` | обязательное, от 2 до 50 символов |

| `email` | обязательное, корректный email |

| `age` | обязательное, от 18 до 120 лет |

```



\## Graceful Shutdown



Go-сервис поддерживает graceful shutdown — корректное завершение работы при получении сигнала остановки.



При нажатии `Ctrl+C` сервер:

1\. Перестаёт принимать новые запросы

2\. Завершает обработку текущих запросов

3\. Выводит логи о завершении



\*\*Пример логов при остановке:\*\*

```text

2026/04/03 00:35:51 Registered shutdown hook: http

2026/04/03 00:35:57 received shutdown signal, starting graceful shutdown

2026/04/03 00:35:57 running shutdown hook: http

2026/04/03 00:35:57 shutdown hook http completed

2026/04/03 00:35:57 shutdown result: <nil>

Тестирование

Запуск тестов Go-сервиса

```bash

cd src/go-service

go test -v ./shutdown/

Результат тестирования пакета shutdown

Все тесты проходят успешно:



```text

=== RUN   TestManager\_RegisterAndShutdownSuccess

\--- PASS: TestManager\_RegisterAndShutdownSuccess (0.04s)

=== RUN   TestManager\_ShutdownWithError

\--- PASS: TestManager\_ShutdownWithError (0.04s)

=== RUN   TestManager\_ShutdownWithTimeout

\--- PASS: TestManager\_ShutdownWithTimeout (1.04s)

=== RUN   TestManager\_ShutdownEmpty

\--- PASS: TestManager\_ShutdownEmpty (0.00s)

=== RUN   TestManager\_ShutdownOrder

\--- PASS: TestManager\_ShutdownOrder (0.04s)

PASS

ok      go-service/shutdown     1.001s


\## Python сервис



\### Запуск Python сервера



```bash

cd src/python-service

python main.py

Сервер запустится на http://127.0.0.1:8000



Примеры запросов

GET /hello — проверка работы Python сервиса



```powershell

curl http://127.0.0.1:8000/hello

Ответ: {"message":"Hello from Python"}



Graceful shutdown для Python

При нажатии Ctrl+C сервер выводит логи:



```text

Received signal 2, starting graceful shutdown...

Shutdown signal received, stopping server...

Graceful shutdown completed

Server stopped


## gRPC сервер (Go)

Go-сервис предоставляет gRPC API на порту **50051**.

### Доступные методы

| Метод | Вход | Выход | Описание |
|-------|------|-------|----------|
| `SayHello` | `{ "name": "string" }` | `{ "message": "string" }` | Возвращает приветствие |

### Пример вызова (через тестовый клиент)

```bash
cd src/go-service
go run test_client.go

Ответ от gRPC сервера: Hello from Go gRPC, Lina
Proto определение
protobuf
syntax = "proto3";

package hello;

option go_package = "go-service/proto";

service Greeter {
  rpc SayHello (HelloRequest) returns (HelloReply);
}

message HelloRequest {
  string name = 1;
}

message HelloReply {
  string message = 1;
}

Логи сервера при вызове gRPC
text
2026/04/03 17:42:30 gRPC server listening on :50051
2026/04/03 17:45:01 gRPC SayHello called with name: Lina

## gRPC клиент на Python

Python сервис может вызывать Go gRPC сервер через эндпоинт `/grpc/{name}`.

### Запуск

**Терминал 1 — Go сервер:**
```bash
cd src/go-service
go run .

Терминал 2 — Python сервер:

```bash
cd src/python-service
python main.py

Терминал 3 - Пример запроса
```bash
curl http://127.0.0.1:8000/grpc/Lina
Ответ:

```json
{"status":"success","message":"Hello from Go gRPC, Lina"}

Файлы Python gRPC клиента
grpc_client.py — функция вызова gRPC

hello_pb2.py — сгенерированные сообщения

hello_pb2_grpc.py — сгенерированный gRPC код

## JWT аутентификация

Go-сервис поддерживает JWT аутентификацию. Python клиент может получать токен и вызывать защищённые эндпоинты.

### Эндпоинты JWT

| Метод | Эндпоинт | Описание |
|-------|----------|----------|
| POST | `/token` | Генерация JWT токена (требуется `{"username": "..."}`) |
| GET | `/protected` | Защищённый эндпоинт (требуется `Authorization: Bearer <token>`) |

### Получение токена

```bash
curl -X POST http://localhost:8080/token \
  -H "Content-Type: application/json" \
  -d '{"username":"lina"}'
Ответ:
```json
{"token":"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."}

Вызов защищённого эндпоинта
```bash
curl -X GET http://localhost:8080/protected \
  -H "Authorization: Bearer <token>"
Ответ:
```json
{"message":"Welcome to protected area","user":"lina"}

Проверка через Python
```bash
# Получить токен через Python
curl http://127.0.0.1:8000/get-token/lina

# Вызвать защищённый эндпоинт через Python
curl "http://127.0.0.1:8000/call-protected?token=<token>"
Структура JWT токена
```json
{
  "username": "lina",
  "exp": 1775320784,
  "iat": 1775234384
}
Секретный ключ: my_super_secret_key_2026 (хранится в Go сервере)

## Тестирование Go

### Структура тестов
src/go-service/
├── main_test.go # тесты для эндпоинтов
├── grpc_server_test.go # тест для gRPC
├── shutdown/
│ ├── manager.go
│ └── manager_test.go # тесты для graceful shutdown
├── main.go
├── grpc_server.go
└── ...

### Запуск тестов

```bash
cd src/go-service
go test -v
Результат тестирования
Все тесты проходят успешно:

```text
=== RUN   TestGrpcSayHello
--- PASS: TestGrpcSayHello (0.05s)
=== RUN   TestPing
--- PASS: TestPing (0.00s)
=== RUN   TestHealth
--- PASS: TestHealth (0.00s)
=== RUN   TestPostUserValid
--- PASS: TestPostUserValid (0.00s)
=== RUN   TestPostUserInvalidAge
--- PASS: TestPostUserInvalidAge (0.00s)
=== RUN   TestPostUserInvalidEmail
--- PASS: TestPostUserInvalidEmail (0.00s)
=== RUN   TestPostTokenValid
--- PASS: TestPostTokenValid (0.00s)
=== RUN   TestProtectedWithoutToken
--- PASS: TestProtectedWithoutToken (0.00s)
=== RUN   TestProtectedWithValidToken
--- PASS: TestProtectedWithValidToken (0.00s)
PASS
ok      go-service      2.931s
Список тестов
Тест	Описание
TestGrpcSayHello	Проверка gRPC метода SayHello
TestPing	GET /ping → 200 + "pong"
TestHealth	GET /health → 200 + "ok"
TestPostUserValid	POST /user с валидными данными → 200 + "valid user"
TestPostUserInvalidAge	POST /user с age < 18 → 400 + ошибка валидации
TestPostUserInvalidEmail	POST /user с неверным email → 400 + ошибка валидации
TestPostTokenValid	POST /token с username → 200 + JWT токен
TestProtectedWithoutToken	GET /protected без токена → 401
TestProtectedWithValidToken	GET /protected с валидным токеном → 200 + "Welcome to protected area"

## Тестирование Python

### Структура тестов
src/python-service/
├── tests/
│ ├── init.py # пустой файл, делает папку модулем
│ └── main_test.py # тесты для эндпоинтов
├── main.py
├── grpc_client.py
└── ...

### Запуск тестов

```bash
cd src/python-service
pytest tests/ -v
Результат тестирования
Все тесты проходят успешно:

```text
collected 5 items

tests/main_test.py::test_hello PASSED
tests/main_test.py::test_grpc_hello PASSED
tests/main_test.py::test_get_token PASSED
tests/main_test.py::test_call_protected_invalid_token PASSED
tests/main_test.py::test_call_protected_valid_token PASSED

5 passed in 0.43s
Список тестов
Тест	Описание
test_hello	GET /hello → 200 + "Hello from Python"
test_grpc_hello	GET /grpc/{name} → вызов Go gRPC
test_get_token	GET /get-token/{username} → получение JWT токена
test_call_protected_invalid_token	GET /call-protected с невалидным токеном → error
test_call_protected_valid_token	GET /call-protected с валидным токеном → success

Примечание: Для успешного прохождения тестов необходимо, чтобы Go сервер был запущен:
```bash
cd src/go-service
go run .