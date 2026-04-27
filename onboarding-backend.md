# ТЗ: Учебный CRUD-сервис

## Задача

Написать с нуля `book-service` — простой каталог книг с CRUD-операциями.

Стек: **Go, Fiber v2, Uber FX, sqlx, PostgreSQL**.

---

## Сущность

**Таблица `book`:**

| Поле       | Тип          | Описание        |
| ---------- | ------------ | --------------- |
| id         | UUID (v7)    | Первичный ключ  |
| title      | VARCHAR(255) | Название        |
| author     | VARCHAR(255) | Автор           |
| year       | INT          | Год издания     |
| created_at | TIMESTAMP    | Дата создания   |
| updated_at | TIMESTAMP    | Дата обновления |

---

## Эндпоинты

| Метод  | URL                 | Описание             |
| ------ | ------------------- | -------------------- |
| POST   | `/api/v1/books`     | Создать книгу        |
| GET    | `/api/v1/books`     | Список всех книг     |
| GET    | `/api/v1/books/:id` | Получить книгу по ID |
| PUT    | `/api/v1/books/:id` | Обновить книгу       |
| DELETE | `/api/v1/books/:id` | Удалить книгу        |

Все ответы оборачиваются в формат `{ "code": 0, "msg": "OK", "result": ... }`.

---

## Архитектура файлов

```
book-service/
├── cmd/app/
│   └── main.go                              # Точка входа: fx.New(app.CreateApp()).Run()
├── config/
│   └── config.go                            # Чтение конфигурации из env-переменных
├── migrations/
│   └── 001_create_books.up.sql              # SQL: CREATE TABLE book
└── internal/
    ├── app/
    │   └── app.go                           # Сборка всех FX-модулей + подключение к БД
    ├── entities/
    │   └── book.go                          # Структуры: Book, CreateBookRequest, UpdateBookRequest
    ├── domain/
    │   ├── fx.go                            # Регистрация usecase и handler в FX
    │   └── book/
    │       ├── repository.go                # Интерфейс Repository (5 методов)
    │       ├── usecase.go                   # Интерфейс UseCase (5 методов)
    │       ├── usecase/
    │       │   └── usecase.go               # Реализация UseCase — вызывает repo, валидирует
    │       └── delivery/http/
    │           └── handler.go               # 5 handler-методов: парсит запрос → usecase → JSON
    ├── repositories/
    │   ├── fx.go                            # Группировка репо-модулей
    │   └── postgres/
    │       ├── fx.go                        # Привязка реализации к интерфейсу через fx.Annotate
    │       └── book.go                      # SQL-запросы: INSERT, SELECT, UPDATE, DELETE
    └── infrastructure/
        ├── fx.go                            # Группировка инфра-модулей
        └── http/
            ├── fx.go                        # Создание сервера + lifecycle hooks (OnStart/OnStop)
            └── server/
                ├── server.go                # Инициализация Fiber, middleware (recover, cors)
                └── routes.go                # MapRoutes() — привязка URL к handler-методам
```

---

## Как слои связаны

```
routes.go  →  handler.go  →  usecase.go  →  repository (book.go)  →  PostgreSQL
   URL           HTTP          логика           SQL
```

Каждый слой знает только о слое ниже **через интерфейс**. Handler зависит от `book.UseCase` (интерфейс), а не от конкретной реализации. UseCase зависит от `book.Repository` (интерфейс). FX связывает интерфейсы с реализациями автоматически.

---

## Что смотреть в как образец

| Что делаешь            | Куда смотреть                                                             |
| ---------------------- | ------------------------------------------------------------------------- |
| Структуры данных       | `internal/entities/commission.go`                                         |
| Интерфейс репозитория  | `internal/domain/commission/repository.go`                                |
| Интерфейс юзкейса      | `internal/domain/commission/usecase.go`                                   |
| Реализация юзкейса     | `internal/domain/commission/usecase/usecase.go`, `create.go`, `update.go` |
| Хендлеры               | `internal/domain/commission/delivery/http/handlers.go`                    |
| SQL-запросы            | `internal/repositories/postgres/commission.go`                            |
| FX-wiring домена       | `internal/domain/fx.go`                                                   |
| FX-wiring репозиториев | `internal/repositories/postgres/fx.go`                                    |
| Роуты                  | `internal/infrastructure/http/server/routes.go`                           |
| Сервер                 | `internal/infrastructure/http/server/server.go`                           |
| Сборка приложения      | `internal/app/app.go`                                                     |
| Точка входа            | `cmd/app/main.go`                                                         |

---

## Проверка

- `go build ./...` компилируется
- CRUD работает через curl или Postman
- SQL параметризован (`$1, $2`, без конкатенации значений в строку)
- UUID генерируются через `uuid.NewV7()`
- Timestamps в UTC

## след тз

итак начальник дал положительную обратную связь и сказал, что сервис надо усложнять, давай дальше двигаться вместе, вот тз:

### 📚 Task: BookStore — User & Library Core Implementation

Цель: Реализовать базовый слой управления пользователями и библиотеками, обеспечив целостность данных и правильную архитектуру.

Стек: Go, sqlx, uber/fx (DI), PostgreSQL.

Что нужно сделать:

1. Domain Models & Database

- User: id, email (unique), name, created_at.
- Library: id, owner_id (FK to User), name, description, is_private (bool).
- Связи: Реализовать корректные Foreign Keys в БД.

2. Core Logic (The "Hard" Part)

- User Service: Регистрация пользователя. Важно: email должен быть валидным, а при попытке создать дубликат — возвращаться понятная ошибка (не просто 500).
- Library Service:
  - Создание библиотеки. Условие: библиотека не может быть создана без существующего owner_id.
  - Удаление библиотеки. Условие: при удалении пользователя все его библиотеки должны удаляться автоматически (Cascade) или через явную логику (зависит от твоего выбора, но это надо реализовать).
- Transactionality: Операция создания библиотеки должна быть атомарной. Если что-то идет не так (например, ошибка в БД), мы не должны оставлять «битых» записей.

3. Бонус:

- Добавить Middleware для логирования входящих запросов к этим сервисам.

доп комментарий:
самое главное здесь юля это тебе научиться
работать с транзакциями с атомарными
операциями что такое атомарные операции я тебе
советую изучить перед тем как приступать к
реализации задачи на атомарных операциях
построена вся целостность внутри кода то есть
если нам важно чтобы какие-то события были или
друг за другом следующие единые, без
прерывания, без половинчатого выполнения,
используются атомарные операции. Разберись
чуть-чуть в этом и приступай к реализации.
