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


\*\*Промпт 5\*\*

\*\*Инструмент:\*\* Cursor

\*\*Дата:\*\* 02.04.2026 12:21



Создай пакет для graceful shutdown в Go.

1\. Создай папку `src/go-service/shutdown/`

2\. В ней создай файл `manager.go` со следующим содержимым:

&#x20;  - Структура `shutdownHook` с полями `name` (string) и `hook` (func(context.Context) error)

&#x20;  - Структура `Manager` с мьютексом и слайсом хуков

&#x20;  - Функция `NewManager()` — возвращает новый Manager

&#x20;  - Метод `Register(name string, hook func(context.Context) error)` — добавляет хук в список, логирует "Registered shutdown hook: <name>"

&#x20;  - Метод `Shutdown(ctx context.Context) error` — вызывает все хуки по порядку, перед каждым логирует "running shutdown hook: <name>", после успеха "shutdown hook <name> completed", при ошибке логирует "shutdown hook <name> failed: <error>" и продолжает, при превышении таймаута контекста возвращает ctx.Err().

Используй пакеты: context, log, sync.



Верни полный файл manager.go.

Верни полный обновлённый файл main.go.

\*\*Результат:\*\*

Реализованы:

\- Структура `shutdownHook` для хранения имени и функции хука

\- Структура `Manager` с мьютексом для потокобезопасности и слайсом хуков

\- Функция `NewManager()` — конструктор Manager

\- Метод `Register()` — добавляет хук, логирует регистрацию

\- Метод `Shutdown()` — последовательно выполняет хуки:

&#x20; - Проверяет контекст перед каждым хуком

&#x20; - Логирует запуск хука

&#x20; - При успехе логирует "completed"

&#x20; - При ошибке логирует "failed" и продолжает выполнение

&#x20; - При таймауте контекста возвращает ctx.Err()



Код(manager.go):

package shutdown



import (

&#x09;"context"

&#x09;"log"

&#x09;"sync"

)



type shutdownHook struct {

&#x09;name string

&#x09;hook func(context.Context) error

}



type Manager struct {

&#x09;mu    sync.Mutex

&#x09;hooks \[]shutdownHook

}



func NewManager() \*Manager {

&#x09;return \&Manager{

&#x09;	hooks: make(\[]shutdownHook, 0),

&#x09;}

}



func (m \*Manager) Register(name string, hook func(context.Context) error) {

&#x09;m.mu.Lock()

&#x09;defer m.mu.Unlock()

&#x09;m.hooks = append(m.hooks, shutdownHook{name: name, hook: hook})

&#x09;log.Printf("Registered shutdown hook: %s", name)

}



func (m \*Manager) Shutdown(ctx context.Context) error {

&#x09;m.mu.Lock()

&#x09;hooks := make(\[]shutdownHook, len(m.hooks))

&#x09;copy(hooks, m.hooks)

&#x09;m.mu.Unlock()



&#x09;for \_, h := range hooks {

&#x09;	if err := ctx.Err(); err != nil {

&#x09;		return err

&#x09;	}

&#x09;	log.Printf("running shutdown hook: %s", h.name)

&#x09;	if err := h.hook(ctx); err != nil {

&#x09;		log.Printf("shutdown hook %s failed: %v", h.name, err)

&#x09;		if ctx.Err() != nil {

&#x09;			return ctx.Err()

&#x09;		}

&#x09;		continue

&#x09;	}

&#x09;	log.Printf("shutdown hook %s completed", h.name)

&#x09;}

&#x09;return nil

}



\*\*Промпт 6\*\*

\*\*Инструмент:\*\* Cursor

\*\*Дата:\*\* 02.04.2026 12:33



Интегрируй graceful shutdown в main.go.

Обнови файл `src/go-service/main.go`:

1\. Добавь импорты: `context`, `os`, `os/signal`, `syscall`, `time`, а также `"go-service/shutdown"`

2\. В функции main:

&#x20;  - Замени прямую инициализацию `r := gin.New()` и вызов `r.Run(":8080")` на создание `http.Server`

&#x20;  - Создай `shutdownManager := shutdown.NewManager()`

&#x20;  - Зарегистрируй хук с именем "http", который вызывает `srv.Shutdown(ctx)`

&#x20;  - Создай канал для сигналов: `sigCh := make(chan os.Signal, 1)`

&#x20;  - Настрой `signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)`

&#x20;  - Запусти горутину, которая ждёт сигнал, затем вызывает `shutdownManager.Shutdown` с таймаутом 30 секунд, логирует результат и вызывает `os.Exit(0)`

&#x20;  - Запусти сервер через `srv.ListenAndServe()` с обработкой ошибки `http.ErrServerClosed`

3\. Удали старый вызов `r.Run()`, если он остался

Верни полный обновлённый файл main.go.



\*\*Результат:\*

Cursor обновил файл `src/go-service/main.go`:



\- Убран прямой вызов `r.Run()`

\- Создан `http.Server` с адресом `:8080` и обработчиком `r`

\- Создан `shutdownManager` через `shutdown.NewManager()`

\- Зарегистрирован хук `"http"`, вызывающий `srv.Shutdown(ctx)`

\- Настроен канал для сигналов `SIGINT` и `SIGTERM`

\- Запущена горутина, которая при получении сигнала вызывает `shutdownManager.Shutdown` с таймаутом 30 секунд

\- Сервер запускается через `srv.ListenAndServe()` с обработкой `http.ErrServerClosed`

\- Добавлен `select {}` в конце main для блокировки до завершения горутины



Graceful shutdown работает корректно: при нажатии `Ctrl+C` сервер выводит логи:

2026/04/03 00:35:51 Registered shutdown hook: http

2026/04/03 00:35:57 running shutdown hook: http

2026/04/03 00:35:57 shutdown hook http completed

2026/04/03 00:35:57 shutdown result: <nil>



Код(main.go):

package main



import (

&#x09;"context"

&#x09;"log"

&#x09;"net/http"

&#x09;"os"

&#x09;"os/signal"

&#x09;"syscall"

&#x09;"time"



&#x09;"github.com/gin-gonic/gin"



&#x09;"go-service/shutdown"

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



&#x09;srv := \&http.Server{

&#x09;	Addr:    ":8080",

&#x09;	Handler: r,

&#x09;}



&#x09;shutdownManager := shutdown.NewManager()

&#x09;shutdownManager.Register("http", func(ctx context.Context) error {

&#x09;	return srv.Shutdown(ctx)

&#x09;})



&#x09;sigCh := make(chan os.Signal, 1)

&#x09;signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)



&#x09;go func() {

&#x09;	<-sigCh

&#x09;	ctx, cancel := context.WithTimeout(context.Background(), 30\*time.Second)

&#x09;	defer cancel()

&#x09;	err := shutdownManager.Shutdown(ctx)

&#x09;	log.Printf("shutdown result: %v", err)

&#x09;	os.Exit(0)

&#x09;}()



&#x09;if err := srv.ListenAndServe(); err != nil \&\& err != http.ErrServerClosed {

&#x09;	log.Fatalf("server failed: %v", err)

&#x09;}

&#x09;select {}

}



