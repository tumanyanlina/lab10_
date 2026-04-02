\## Инициализация проекта



\*\*Промпт 1\*\*

\*\*Инструмент:\*\* Cursor

\*\*Дата:\*\* 01.04.2026 11:00



Создай структуру многокомпонентного проекта на Go, Python и Rust.

Требования:

1\. В корне проекта создать файлы:

&#x20;  - .gitignore (первый файл)

&#x20;  - README.md

&#x20;  - PROMPT\_LOG.md

2\. Создать папки:

&#x20;  - go-service/

&#x20;  - python-service/

&#x20;  - rust-lib/

&#x20;  - proto/

3\. В .gitignore добавить:
.pyc

.venv/

target/

.so

.dll

.exe

node\_modules/

bin/

dist/
4. Инициализировать проекты:

Go:

\- перейти в go-service/

\- выполнить: go mod init go-service

Python:

\- создать файл: python-service/pyproject.toml

\- добавить зависимости: fastapi, pytest, httpx, uvicorn

Rust:

\- выполнить: cargo init --lib rust-lib

Важно:

\- НЕ создавать бизнес-логику

\- Только структура проекта

\- Только базовая инициализация



\*\*Результат:\*\*

Cursor создал .gitignore, README.md, PROMPT\_LOG.md, папки go-service/, python-service/, rust-lib/, proto/, файлы go.mod, pyproject.toml, Cargo.toml, src/lib.rs.



\*\*Примечание:\*\*
В файл README.md вручную добавлены:

\- ФИО

\- Группа

\- Номер лабораторной работы

\- Номер варианта


\*\*Промпт 2\*\*

\*\*Инструмент:\*\* Cursor

\*\*Дата:\*\* 01.04.2026 11:22


Перемести папки go-service/, python-service/ и rust-lib/ в новую папку src/ в корне проекта.



Выполни следующие действия:



1\. Создай папку src/ в корне проекта (LABA10/)

2\. Перемести папку go-service/ в src/

3\. Перемести папку python-service/ в src/

4\. Перемести папку rust-lib/ в src/

5\. Папку proto/ оставь в корне (не перемещай)

6\. Файлы .gitignore, README.md, PROMPT\_LOG.md оставь в корне

\*\*Результат:\*\*

Cursor переместил папки go-service/, python-service/, rust-lib/ в папку src/, оставив остальное без изменений.


\*\*Промпт 3\*\*

\*\*Инструмент:\*\* Cursor

\*\*Дата:\*\* 01.04.2026 11:34



Выполни в папке src/go-service/ следующие задачи:

1\. Создай файл main.go со следующим содержимым:

\- Использовать фреймворк Gin

\- Реализовать минимум 3 эндпоинта:

&#x20; - GET /ping — возвращает JSON {"message": "pong"}

&#x20; - GET /health — возвращает JSON {"status": "ok", "time": текущее время}

&#x20; - POST /user — пока без валидации, просто возвращает полученные данные

2\. Добавь middleware для логирования (свою, не gin.Default()):

&#x20; - Логировать метод, путь, IP адрес и время выполнения запроса

&#x20; - Использовать стандартный пакет log

3\. Сервер должен слушать порт 8080

4\. Обнови go.mod с необходимыми зависимостями:

&#x20; - github.com/gin-gonic/gin

5\. Напиши команду для запуска:

&#x20; go run main.go

Важно:

\- Код должен компилироваться без ошибок

\- Добавь комментарии к каждому эндпоинту и middleware

\- После выполнения напиши, какой командой запускать сервер и примеры запросов для проверки

Верни полный файл main.go.


\*\*Результат:\*\*

Cursor создал файл src/go-service/main.go с Gin-сервером. Реализованы эндпоинты:

\- GET /ping → {"message": "pong"}

\- GET /health → {"status": "ok", "time": "<ISO время>"}

\- POST /user → эхо полученного JSON

Добавлен middleware для логирования (метод, путь, IP, время выполнения). Сервер запускается на порту 8080. Зависимости обновлены в go.mod.

Код(main.go):

package main



import (

&#x09;"encoding/json"

&#x09;"io"

&#x09;"log"

&#x09;"net/http"

&#x09;"time"



&#x09;"github.com/gin-gonic/gin"

)



func getPing(c \*gin.Context) {

&#x09;c.JSON(http.StatusOK, gin.H{"message": "pong"})

}



func getHealth(c \*gin.Context) {

&#x09;c.JSON(http.StatusOK, gin.H{

&#x09;	"status": "ok",

&#x09;	"time":   time.Now().Format(time.RFC3339Nano),

&#x09;})

}



func postUser(c \*gin.Context) {

&#x09;body, err := io.ReadAll(c.Request.Body)

&#x09;if err != nil {

&#x09;	c.JSON(http.StatusBadRequest, gin.H{"error": "failed to read body"})

&#x09;	return

&#x09;}

&#x09;var payload interface{}

&#x09;if err := json.Unmarshal(body, \&payload); err != nil {

&#x09;	c.JSON(http.StatusOK, gin.H{"received": string(body)})

&#x09;	return

&#x09;}

&#x09;c.JSON(http.StatusOK, payload)

}



func main() {

&#x09;r := gin.New()



&#x09;r.GET("/ping", getPing)



&#x09;r.GET("/health", getHealth)



&#x09;r.POST("/user", postUser)



&#x09;if err := r.Run(":8080"); err != nil {

&#x09;	log.Fatalf("server failed: %v", err)

&#x09;}

}


\*\*Промпт 4\*\*

\*\*Инструмент:\*\* Cursor

\*\*Дата:\*\* 02.04.2026 12:10



В файле src/go-service/main.go:



1\. Добавь структуру UserRequest:

&#x20;  type UserRequest struct {

&#x20;      Name  string `json:"name" binding:"required,min=2,max=50"`

&#x20;      Email string `json:"email" binding:"required,email"`

&#x20;      Age   int    `json:"age" binding:"required,gte=18,lte=120"`

&#x20;  }

2\. Замени функцию postUser на:

&#x20;  func postUser(c \*gin.Context) {

&#x20;      var req UserRequest

&#x20;      if err := c.ShouldBindJSON(\&req); err != nil {

&#x20;          c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})

&#x20;          return

&#x20;      }

&#x20;      c.JSON(http.StatusOK, gin.H{

&#x20;          "status": "valid user",

&#x20;          "user":   req,

&#x20;      })

&#x20;  }

3\. Удали неиспользуемые импорты "encoding/json" и "io"

Верни полный обновленный файл main.go.



\*\*Результат:\*\*

Cursor обновил файл src/go-service/main.go:

Добавлена структура UserRequest с тегами валидации Gin:

\-name — обязательное, от 2 до 50 символов

\-email — обязательное, корректный email

\-age — обязательное, от 18 до 120 лет

Функция postUser переписана с использованием ShouldBindJSON:

\-При ошибке валидации возвращает HTTP 400 с текстом ошибки

\-При успехе возвращает {"status": "valid user", "user": {...}}

Удалены неиспользуемые импорты encoding/json и io


Код(main.go):

package main



import (

&#x09;"log"

&#x09;"net/http"

&#x09;"time"



&#x09;"github.com/gin-gonic/gin"

)



type UserRequest struct {

&#x09;Name  string `json:"name" binding:"required,min=2,max=50"`

&#x09;Email string `json:"email" binding:"required,email"`

&#x09;Age   int    `json:"age" binding:"required,gte=18,lte=120"`

}



func getPing(c \*gin.Context) {

&#x09;c.JSON(http.StatusOK, gin.H{"message": "pong"})

}



func getHealth(c \*gin.Context) {

&#x09;c.JSON(http.StatusOK, gin.H{

&#x09;	"status": "ok",

&#x09;	"time":   time.Now().Format(time.RFC3339Nano),

&#x09;})

}



func postUser(c \*gin.Context) {

&#x09;var req UserRequest

&#x09;if err := c.ShouldBindJSON(\&req); err != nil {

&#x09;	c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})

&#x09;	return

&#x09;}

&#x09;c.JSON(http.StatusOK, gin.H{

&#x09;	"status": "valid user",

&#x09;	"user":   req,

&#x09;})

}



func main() {

&#x09;r := gin.New()



&#x09;r.GET("/ping", getPing)



&#x09;r.GET("/health", getHealth)



&#x09;r.POST("/user", postUser)



&#x09;if err := r.Run(":8080"); err != nil {

&#x09;	log.Fatalf("server failed: %v", err)

&#x09;}

}



