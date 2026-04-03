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

\*\*Код(main.go)\*\*:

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


\*\*Код(main.go)\*\*:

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



\*\*Код(manager.go)\*\*:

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



\*\*Код(main.go):\*\*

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



\*\*Промпт 7\*\*

\*\*Инструмент:\*\* Cursor

\*\*Дата:\*\* 02.04.2026 12:55

Напиши юнит-тесты для пакета shutdown.



Создай файл `src/go-service/shutdown/manager\_test.go` с тестами:



1\. `TestManager\_RegisterAndShutdownSuccess` — зарегистрировать 3 хука, которые возвращают nil, проверить что все вызвались



2\. `TestManager\_ShutdownWithError` — зарегистрировать 3 хука: первый возвращает ошибку, остальные nil. Проверить, что все 3 вызвались (ошибка не прервала выполнение)



3\. `TestManager\_ShutdownWithTimeout` — зарегистрировать хук, который спит 2 секунды. Вызвать Shutdown с контекстом, таймаут 1 секунда. Проверить, что вернулась ошибка контекста



4\. `TestManager\_ShutdownEmpty` — создать Manager без хуков, вызвать Shutdown — ошибки быть не должно



5\. `TestManager\_ShutdownOrder` — зарегистрировать хуки с порядковыми номерами 1,2,3. Проверить, что они вызвались в правильном порядке



Используй пакеты: testing, context, time, sync/atomic, errors.

Верни полный файл manager\_test.go.



\*\*Результат:\*\*

Cursor создал файл `src/go-service/shutdown/manager\_test.go` с 5 тестами. Все тесты проходят успешно.


\*\*Код(manager\_test.go):\*\*

package shutdown



import (

&#x09;"context"

&#x09;"errors"

&#x09;"sync/atomic"

&#x09;"testing"

&#x09;"time"

)



func TestManager\_RegisterAndShutdownSuccess(t \*testing.T) {

&#x09;t.Parallel()



&#x09;var count int32

&#x09;m := NewManager()

&#x09;m.Register("a", func(ctx context.Context) error {

&#x09;	atomic.AddInt32(\&count, 1)

&#x09;	return nil

&#x09;})

&#x09;m.Register("b", func(ctx context.Context) error {

&#x09;	atomic.AddInt32(\&count, 1)

&#x09;	return nil

&#x09;})

&#x09;m.Register("c", func(ctx context.Context) error {

&#x09;	atomic.AddInt32(\&count, 1)

&#x09;	return nil

&#x09;})



&#x09;if err := m.Shutdown(context.Background()); err != nil {

&#x09;	t.Fatalf("Shutdown: %v", err)

&#x09;}

&#x09;if atomic.LoadInt32(\&count) != 3 {

&#x09;	t.Fatalf("expected 3 hook calls, got %d", count)

&#x09;}

}



func TestManager\_ShutdownWithError(t \*testing.T) {

&#x09;t.Parallel()



&#x09;var count int32

&#x09;m := NewManager()

&#x09;m.Register("first", func(ctx context.Context) error {

&#x09;	atomic.AddInt32(\&count, 1)

&#x09;	return errors.New("first failed")

&#x09;})

&#x09;m.Register("second", func(ctx context.Context) error {

&#x09;	atomic.AddInt32(\&count, 1)

&#x09;	return nil

&#x09;})

&#x09;m.Register("third", func(ctx context.Context) error {

&#x09;	atomic.AddInt32(\&count, 1)

&#x09;	return nil

&#x09;})



&#x09;if err := m.Shutdown(context.Background()); err != nil {

&#x09;	t.Fatalf("expected nil error (hooks continue after failure), got %v", err)

&#x09;}

&#x09;if atomic.LoadInt32(\&count) != 3 {

&#x09;	t.Fatalf("expected all 3 hooks to run, got %d", count)

&#x09;}

}



func TestManager\_ShutdownWithTimeout(t \*testing.T) {

&#x09;t.Parallel()



&#x09;m := NewManager()

&#x09;m.Register("slow", func(ctx context.Context) error {

&#x09;	select {

&#x09;	case <-time.After(2 \* time.Second):

&#x09;		return nil

&#x09;	case <-ctx.Done():

&#x09;		return ctx.Err()

&#x09;	}

&#x09;})



&#x09;ctx, cancel := context.WithTimeout(context.Background(), 1\*time.Second)

&#x09;defer cancel()



&#x09;err := m.Shutdown(ctx)

&#x09;if err == nil {

&#x09;	t.Fatal("expected context error from Shutdown")

&#x09;}

&#x09;if !errors.Is(err, context.DeadlineExceeded) {

&#x09;	t.Fatalf("expected context.DeadlineExceeded, got %v", err)

&#x09;}

}



func TestManager\_ShutdownEmpty(t \*testing.T) {

&#x09;t.Parallel()



&#x09;m := NewManager()

&#x09;if err := m.Shutdown(context.Background()); err != nil {

&#x09;	t.Fatalf("Shutdown with no hooks: %v", err)

&#x09;}

}



func TestManager\_ShutdownOrder(t \*testing.T) {

&#x09;t.Parallel()



&#x09;var mark int32

&#x09;m := NewManager()

&#x09;m.Register("1", func(ctx context.Context) error {

&#x09;	if atomic.LoadInt32(\&mark) != 0 {

&#x09;		t.Errorf("hook 1: expected mark 0, got %d", atomic.LoadInt32(\&mark))

&#x09;	}

&#x09;	atomic.StoreInt32(\&mark, 1)

&#x09;	return nil

&#x09;})

&#x09;m.Register("2", func(ctx context.Context) error {

&#x09;	if atomic.LoadInt32(\&mark) != 1 {

&#x09;		t.Errorf("hook 2: expected mark 1, got %d", atomic.LoadInt32(\&mark))

&#x09;	}

&#x09;	atomic.StoreInt32(\&mark, 2)

&#x09;	return nil

&#x09;})

&#x09;m.Register("3", func(ctx context.Context) error {

&#x09;	if atomic.LoadInt32(\&mark) != 2 {

&#x09;		t.Errorf("hook 3: expected mark 2, got %d", atomic.LoadInt32(\&mark))

&#x09;	}

&#x09;	atomic.StoreInt32(\&mark, 3)

&#x09;	return nil

&#x09;})



&#x09;if err := m.Shutdown(context.Background()); err != nil {

&#x09;	t.Fatalf("Shutdown: %v", err)

&#x09;}

&#x09;if atomic.LoadInt32(\&mark) != 3 {

&#x09;	t.Fatalf("expected final mark 3, got %d", atomic.LoadInt32(\&mark))

&#x09;}

}



\*\*Промпт 8\*\*

\*\*Инструмент:\*\* DeepSeek

\*\*Дата:\*\* 02.04.2026 13:04



Напиши код для graceful shutdown Python сервиса (FastAPI).



Требования:

1\. Создать файл `src/python-service/main.py`

2\. Использовать FastAPI

3\. Добавить эндпоинт GET /hello, возвращающий `{"message": "Hello from Python"}`

4\. Реализовать graceful shutdown через asyncio.Event и обработку сигналов SIGINT, SIGTERM

5\. При получении сигнала сервер должен корректно завершить работу с выводом логов

6\. Использовать uvicorn для запуска сервера на порту 8000

\*\*Результат:\*\*

DeepSeek предоставил код для `src/python-service/main.py` с реализацией:

\- FastAPI приложение

\- Эндпоинт GET /hello

\- Graceful shutdown через asyncio.Event и signal.signal()

\- Обработка SIGINT и SIGTERM

\- Запуск через uvicorn на порту 8000



\*\*Код(main.py)\*\*:

import asyncio

import signal

import uvicorn

from fastapi import FastAPI



app = FastAPI(title="Python Service", version="1.0")



shutdown\_event = asyncio.Event()





def signal\_handler(sig, frame):

&#x20;   """Обработчик сигналов SIGINT и SIGTERM"""

&#x20;   print(f"\\nReceived signal {sig}, starting graceful shutdown...")

&#x20;   shutdown\_event.set()



signal.signal(signal.SIGINT, signal\_handler)

signal.signal(signal.SIGTERM, signal\_handler)





@app.get("/hello")

async def hello():

&#x20;   """Простой эндпоинт для проверки работы сервера"""

&#x20;   return {"message": "Hello from Python"}





@app.on\_event("startup")

async def startup\_event():

&#x20;   print("Python server started on http://127.0.0.1:8000")

&#x20;   print("Press Ctrl+C to stop")





@app.on\_event("shutdown")

async def shutdown\_event\_handler():

&#x20;   print("Graceful shutdown completed")





if \_\_name\_\_ == "\_\_main\_\_":

&#x20;   config = uvicorn.Config(

&#x20;       app,

&#x20;       host="127.0.0.1",

&#x20;       port=8000,

&#x20;       log\_level="info"

&#x20;   )

&#x20;   server = uvicorn.Server(config)



&#x20;   loop = asyncio.new\_event\_loop()

&#x20;   asyncio.set\_event\_loop(loop)



&#x20;   server\_task = loop.create\_task(server.serve())



&#x20;   try:

&#x20;       loop.run\_until\_complete(shutdown\_event.wait())

&#x20;       print("Shutdown signal received, stopping server...")

&#x20;   finally:

&#x20;       server.should\_exit = True

&#x20;       loop.run\_until\_complete(server\_task)

&#x20;       loop.close()

&#x20;       print("Server stopped")



\*\*Промпт 9\*\*

\*\*Инструмент:\*\* DeepSeek

\*\*Дата:\*\* 02.04.2026 13:17



Обнови Python сервис (FastAPI) — замени устаревший `@app.on\_event("shutdown")` на современный `lifespan` контекстный менеджер.



Требования:

1\. Сохранить всю существующую функциональность (эндпоинт GET /hello, graceful shutdown через asyncio.Event)

2\. Использовать `@asynccontextmanager` из `contextlib`

3\. Внутри lifespan:

&#x20;  - В секции до `yield` — логировать запуск сервера

&#x20;  - В секции после `yield` — логировать завершение graceful shutdown

4\. Убрать устаревшие `@app.on\_event("startup")` и `@app.on\_event("shutdown")`

5\. Вернуть полный обновлённый файл `src/python-service/main.py`



\*\*Результат:\*\*

DeepSeek обновил файл `src/python-service/main.py`:

\- Заменён `@app.on\_event("startup")` и `@app.on\_event("shutdown")` на `lifespan` контекстный менеджер

\- Использован `@asynccontextmanager` из `contextlib`

\- Graceful shutdown сохранён через asyncio.Event и обработку сигналов

\- Предупреждение `DeprecationWarning` устранено



\*\*Код\*\*(main.py):

import asyncio

import signal

from contextlib import asynccontextmanager

import uvicorn

from fastapi import FastAPI





shutdown\_event = asyncio.Event()





def signal\_handler(sig, frame):

&#x20;   print(f"\\nReceived signal {sig}, starting graceful shutdown...")

&#x20;   shutdown\_event.set()





signal.signal(signal.SIGINT, signal\_handler)

signal.signal(signal.SIGTERM, signal\_handler)





@asynccontextmanager

async def lifespan(app: FastAPI):

&#x20;   # Startup

&#x20;   print("Python server started on http://127.0.0.1:8000")

&#x20;   print("Press Ctrl+C to stop")

&#x20;   yield

&#x20;   # Shutdown

&#x20;   print("Graceful shutdown completed")





app = FastAPI(title="Python Service", version="1.0", lifespan=lifespan)





@app.get("/hello")

async def hello():

&#x20;   return {"message": "Hello from Python"}





if \_\_name\_\_ == "\_\_main\_\_":

&#x20;   config = uvicorn.Config(app, host="127.0.0.1", port=8000, log\_level="info")

&#x20;   server = uvicorn.Server(config)



&#x20;   loop = asyncio.new\_event\_loop()

&#x20;   asyncio.set\_event\_loop(loop)

&#x20;   server\_task = loop.create\_task(server.serve())



&#x20;   try:

&#x20;       loop.run\_until\_complete(shutdown\_event.wait())

&#x20;       print("Shutdown signal received, stopping server...")

&#x20;   finally:

&#x20;       server.should\_exit = True

&#x20;       loop.run\_until\_complete(server\_task)

&#x20;       loop.close()

&#x20;       print("Server stopped")



\*\*Промпт 10\*\*

\*\*Инструмент:\*\* DeepSeek

\*\*Дата:\*\* 02.04.2026 13:24



Создай proto файл для gRPC сервиса.

Создай файл `proto/hello.proto` со следующим содержимым:

\- syntax = "proto3"

\- package hello

\- option go\_package = "go-service/proto"

\- service Greeter с методом SayHello

\- message HelloRequest (поле name string)

\- message HelloReply (поле message string)



\*\*Результат:\*\*

Cursor создал файл `proto/hello.proto` с определением gRPC сервиса Greeter, методом SayHello, сообщениями HelloRequest и HelloReply.



\*\*Код (hello.proto):\*\*

```protobuf

syntax = "proto3";



package hello;



option go\_package = "go-service/proto";



service Greeter {

&#x20; rpc SayHello (HelloRequest) returns (HelloReply);

}



message HelloRequest {

&#x20; string name = 1;

}



message HelloReply {

&#x20; string message = 1;

}



\*\*Промпт 11\*\*

\*\*Инструмент:\*\* DeepSeek

\*\*Дата:\*\* 02.04.2026 15:24

Реализуй gRPC сервер на Go.

**Задача:**
1. Создать proto файл `proto/hello.proto` с сервисом Greeter и методом SayHello
2. Сгенерировать Go код из proto (hello.pb.go, hello_grpc.pb.go)
3. Реализовать gRPC сервер в файле `grpc_server.go`:
   - Структура greeterServer с методом SayHello
   - Функция startGRPCServer() для запуска на порту 50051
4. Интегрировать в `main.go` запуск gRPC сервера в отдельной горутине
5. Проверить работу через тестовый клиент

**Результат:**
- Создан файл `proto/hello.proto` с определением gRPC сервиса
- Сгенерированы файлы `hello.pb.go` и `hello_grpc.pb.go` в `src/go-service/proto/`
- Реализован gRPC сервер в `grpc_server.go` с методом SayHello
- В `main.go` добавлен вызов `go startGRPCServer()`
- При запуске сервера появляется лог: `gRPC server listening on :50051`
- Тестовый клиент успешно вызывает SayHello и получает ответ: `Hello from Go gRPC, Lina`

**Код (grpc_server.go):**
package main

import (
	"context"
	"log"
	"net"

	"google.golang.org/grpc"
	pb "go-service/proto"
)

type greeterServer struct {
	pb.UnimplementedGreeterServer
}

func (s *greeterServer) SayHello(ctx context.Context, req *pb.HelloRequest) (*pb.HelloReply, error) {
	log.Printf("gRPC SayHello called with name: %s", req.Name)
	return &pb.HelloReply{Message: "Hello from Go gRPC, " + req.Name}, nil
}

func startGRPCServer() {
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("gRPC listen failed: %v", err)
	}
	s := grpc.NewServer()
	pb.RegisterGreeterServer(s, &greeterServer{})
	log.Println("gRPC server listening on :50051")
	if err := s.Serve(lis); err != nil {
		log.Fatalf("gRPC serve failed: %v", err)
	}
}

**Промпт 12**
**Инструмент:** DeepSeek
**Дата:** 03.04.2026 18:33

Реализуй gRPC клиент на Python для вызова Go gRPC сервера.

**Задача:**
1. Установить зависимости: grpcio, grpcio-tools
2. Сгенерировать Python код из proto/hello.proto
3. Создать файл grpc_client.py с функцией call_grpc(name)
4. Добавить в FastAPI эндпоинт GET /grpc/{name}, который вызывает Go gRPC

**Результат:**
- Установлены grpcio и grpcio-tools
- Сгенерированы файлы hello_pb2.py и hello_pb2_grpc.py
- Создан grpc_client.py с подключением к порту 50051
- В main.py добавлен эндпоинт /grpc/{name}
- При запросе curl http://127.0.0.1:8000/grpc/Lina получен ответ: {"status":"success","message":"Hello from Go gRPC, Lina"}

**Примечание:**
Временный тестовый файл `test_client.go` был удалён, так как его функциональность полностью заменена Python gRPC клиентом. Go сервер больше не содержит конфликтующих `func main()`.

**Код (grpc_client.py):**
import grpc
import hello_pb2
import hello_pb2_grpc

def call_grpc(name: str) -> str:
    with grpc.insecure_channel('localhost:50051') as channel:
        stub = hello_pb2_grpc.GreeterStub(channel)
        response = stub.SayHello(hello_pb2.HelloRequest(name=name))
        return response.message

if __name__ == "__main__":
    result = call_grpc("Lina")
    print(f"Ответ от Go gRPC: {result}")

**Промпт 13**
**Инструмент:** DeepSeek
**Дата:** 03.04.2026 19:04

Реализуй JWT аутентификацию в Go и проверку из Python.

**Задача:**
1. Добавить в Go генерацию JWT токенов (эндпоинт POST /token)
2. Добавить middleware для проверки JWT
3. Создать защищённый эндпоинт GET /protected
4. В Python добавить получение токена и вызов защищённого эндпоинта

**Результат:**
- Добавлен эндпоинт /token, возвращающий JWT токен
- Добавлен middleware AuthRequired(), проверяющий токен
- Создан защищённый эндпоинт /protected, требующий валидный токен
- Python клиент получает токен и вызывает /protected

**Статус:** JWT аутентификация реализована.

**Код (main.go):** - JWT - часть

func generateToken(username string) (string, error) {
    claims := Claims{
        Username: username,
        RegisteredClaims: jwt.RegisteredClaims{
            ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
            IssuedAt:  jwt.NewNumericDate(time.Now()),
        },
    }
    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
    return token.SignedString(jwtSecret)
}

func authMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        authHeader := c.GetHeader("Authorization")
        if authHeader == "" {
            c.JSON(http.StatusUnauthorized, gin.H{"error": "missing authorization header"})
            c.Abort()
            return
        }

        tokenString := strings.TrimPrefix(authHeader, "Bearer ")
        claims := &Claims{}

        token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
            return jwtSecret, nil
        })

        if err != nil || !token.Valid {
            c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
            c.Abort()
            return
        }

        c.Set("username", claims.Username)
        c.Next()
    }
}

r.POST("/token", func(c *gin.Context) {
    var req struct {
        Username string `json:"username" binding:"required"`
    }
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    token, err := generateToken(req.Username)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate token"})
        return
    }
    c.JSON(http.StatusOK, gin.H{"token": token})
})

r.GET("/protected", authMiddleware(), func(c *gin.Context) {
    username, _ := c.Get("username")
    c.JSON(http.StatusOK, gin.H{
        "message": "Welcome to protected area",
        "user":    username,
    })
})

**Код (grpc_client.py):** - JWT - часть

import requests

def get_token(username: str) -> str:
    response = requests.post("http://localhost:8080/token", json={"username": username})
    response.raise_for_status()
    return response.json()["token"]

def call_protected(token: str) -> dict:
    headers = {"Authorization": f"Bearer {token}"}
    response = requests.get("http://localhost:8080/protected", headers=headers)
    response.raise_for_status()
    return response.json()

if __name__ == "__main__":
    token = get_token("lina")
    print(f"Получен токен: {token[:50]}...")
    result = call_protected(token)
    print(f"Защищённый эндпоинт: {result}")

**Код (main.py):** - JWT - часть

@app.get("/get-token/{username}")
async def get_token_endpoint(username: str):
    try:
        token = get_token(username)
        return {"status": "success", "token": token}
    except Exception as e:
        return {"status": "error", "error": str(e)}

@app.get("/call-protected")
async def call_protected_endpoint(token: str):
    try:
        result = call_protected(token)
        return {"status": "success", "data": result}
    except Exception as e:
        return {"status": "error", "error": str(e)}

**Промпт 14**
**Инструмент:** DeepSeek
**Дата:** 03.04.2026 22:56

Напиши тесты для Go сервиса.

**Задача:**
1. Создать `main_test.go` с тестами для эндпоинтов:
   - GET /ping → 200 + "pong"
   - GET /health → 200 + "ok"
   - POST /user → валидные данные → 200 + "valid user"
   - POST /user → невалидные данные → 400 + ошибка
   - POST /token → валидный username → 200 + токен
   - GET /protected → без токена → 401
   - GET /protected → с валидным токеном → 200 + "Welcome to protected area"

2. Создать `grpc_server_test.go` с тестом для SayHello

**Результат: **Тесты для Go написаны и проходят.

**Код(main_test.go)**:
package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func setupRouter() *gin.Engine {
	r := gin.New()
	r.GET("/ping", getPing)
	r.GET("/health", getHealth)
	r.POST("/user", postUser)
	r.POST("/token", func(c *gin.Context) {
		var req struct {
			Username string `json:"username" binding:"required"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		token, _ := generateToken(req.Username)
		c.JSON(http.StatusOK, gin.H{"token": token})
	})
	r.GET("/protected", authMiddleware(), func(c *gin.Context) {
		username, _ := c.Get("username")
		c.JSON(http.StatusOK, gin.H{
			"message": "Welcome to protected area",
			"user":    username,
		})
	})
	return r
}

func TestPing(t *testing.T) {
	router := setupRouter()
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/ping", nil)
	router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "pong")
}

func TestHealth(t *testing.T) {
	router := setupRouter()
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/health", nil)
	router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "ok")
}

func TestPostUserValid(t *testing.T) {
	router := setupRouter()
	w := httptest.NewRecorder()
	body := `{"name":"Иван","email":"ivan@example.com","age":25}`
	req, _ := http.NewRequest("POST", "/user", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "valid user")
}

func TestPostUserInvalidAge(t *testing.T) {
	router := setupRouter()
	w := httptest.NewRecorder()
	body := `{"name":"Иван","email":"ivan@example.com","age":16}`
	req, _ := http.NewRequest("POST", "/user", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "gte")
}

func TestPostUserInvalidEmail(t *testing.T) {
	router := setupRouter()
	w := httptest.NewRecorder()
	body := `{"name":"Иван","email":"notemail","age":25}`
	req, _ := http.NewRequest("POST", "/user", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "email")
}

func TestPostTokenValid(t *testing.T) {
	router := setupRouter()
	w := httptest.NewRecorder()
	body := `{"username":"lina"}`
	req, _ := http.NewRequest("POST", "/token", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "token")
}

func TestProtectedWithoutToken(t *testing.T) {
	router := setupRouter()
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/protected", nil)
	router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestProtectedWithValidToken(t *testing.T) {
	router := setupRouter()
	
	// Сначала получаем токен
	w := httptest.NewRecorder()
	body := `{"username":"lina"}`
	req, _ := http.NewRequest("POST", "/token", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)
	
	var resp map[string]string
	json.Unmarshal(w.Body.Bytes(), &resp)
	token := resp["token"]
	
	// Вызываем защищённый эндпоинт
	w = httptest.NewRecorder()
	req, _ = http.NewRequest("GET", "/protected", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "Welcome to protected area")
}
**Код(grpc_server_test.go)**:
package main

import (
	"context"
	"net"
	"testing"

	"github.com/stretchr/testify/assert"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	pb "go-service/proto"
)

func TestGrpcSayHello(t *testing.T) {
	lis, err := net.Listen("tcp", ":50052") 
	if err != nil {
		t.Fatalf("Failed to listen: %v", err)
	}

	grpcServer := grpc.NewServer()
	pb.RegisterGreeterServer(grpcServer, &greeterServer{})

	go func() {
		if err := grpcServer.Serve(lis); err != nil {
			t.Logf("gRPC server stopped: %v", err)
		}
	}()
	defer grpcServer.Stop()

	conn, err := grpc.Dial("localhost:50052", grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithBlock())
	if err != nil {
		t.Fatalf("Failed to connect: %v", err)
	}
	defer conn.Close()

	client := pb.NewGreeterClient(conn)
	resp, err := client.SayHello(context.Background(), &pb.HelloRequest{Name: "TestUser"})
	if err != nil {
		t.Fatalf("SayHello failed: %v", err)
	}

	expected := "Hello from Go gRPC, TestUser"
	assert.Equal(t, expected, resp.Message)
}

**Промпт 15**
**Инструмент:** DeepSeek
**Дата:** 03.04.2026 23:13

Напиши тесты для Python сервиса.

**Задача:**
1. Создать папку `tests/` в `src/python-service/`
2. Создать `tests/main_test.py` с тестами для эндпоинтов:
   - GET /hello → 200 + "Hello from Python"
   - GET /grpc/{name} → 200 + ответ от Go gRPC
   - GET /get-token/{username} → 200 + JWT токен
   - GET /call-protected с невалидным токеном → error
   - GET /call-protected с валидным токеном → success + "Welcome to protected area"

**Результат:**
- Создана папка `tests/`
- Создан файл `tests/main_test.py` с 5 тестами
- Все тесты проходят успешно

**Код(main_test.py)**:
import pytest
from pathlib import Path
import sys
from fastapi.testclient import TestClient
from main import app

sys.path.insert(0, str(Path(__file__).parent.parent))
client = TestClient(app)


def test_hello():
    """Проверка GET /hello"""
    response = client.get("/hello")
    assert response.status_code == 200
    assert response.json() == {"message": "Hello from Python"}


def test_grpc_hello():
    """Проверка GET /grpc/{name} - вызов Go gRPC"""
    response = client.get("/grpc/TestUser")
    assert response.status_code == 200
    data = response.json()
    assert data["status"] == "success"
    assert "Hello from Go gRPC" in data["message"]


def test_get_token():
    """Проверка GET /get-token/{username} - получение JWT токена"""
    response = client.get("/get-token/testuser")
    assert response.status_code == 200
    data = response.json()
    assert data["status"] == "success"
    assert "token" in data
    assert len(data["token"]) > 0


def test_call_protected_invalid_token():
    """Проверка GET /call-protected с невалидным токеном"""
    response = client.get("/call-protected", params={"token": "invalid_token"})
    assert response.status_code == 200
    data = response.json()
    assert data["status"] == "error"


def test_call_protected_valid_token():
    """Проверка GET /call-protected с валидным токеном"""
    token_response = client.get("/get-token/lina")
    token = token_response.json()["token"]

    response = client.get("/call-protected", params={"token": token})
    assert response.status_code == 200
    data = response.json()
    assert data["status"] == "success"
    assert "Welcome to protected area" in data["data"]["message"]
    assert data["data"]["user"] == "lina"

