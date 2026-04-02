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

