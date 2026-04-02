\# Лабораторная работа №10  

\## Веб-разработка: FastAPI (Python) vs Gin (Go)



\## Студент



ФИО: Туманян Лина Врежовна 

Группа: 220032-11



\## Вариант задания: 7 



Средней сложности:

1, 3, 7



Повышенной сложности:

1, 3



\## Описание проекта



Проект реализует взаимодействие между сервисами на Go и Python.

Go сервис предоставляет REST и gRPC API.

Python сервис взаимодействует с Go через HTTP и gRPC.

Rust используется как библиотека для вычислений.



\## Используемые технологии



Go:

\- Gin



Python:

\- FastAPI



Rust:

\- PyO3



\## Запуск сервера



```bash

cd src/go-service

go run main.go

Сервер запустится на http://localhost:8080



Примеры запросов (Windows PowerShell)

GET /ping — проверка доступности



```powershell

curl http://localhost:8080/ping

Ответ: {"message":"pong"}



GET /health — статус сервиса



```powershell

curl http://localhost:8080/health

Ответ: {"status":"ok","time":"2026-04-02T23:42:04.8177148+03:00"}



POST /user — отправка данных (пока без валидации)



```powershell

curl -X POST http://localhost:8080/user -H "Content-Type: application/json" -d "{\\"name\\":\\"Иван\\",\\"email\\":\\"ivan@example.com\\",\\"age\\":25}"

Ответ: {"age":25,"email":"ivan@example.com","name":"Иван"}



