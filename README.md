# Test_task_ozon

## Описание

Многоуровневый backend на Go с GraphQL API для работы с постами и комментариями. Поддерживаются два режима хранения: PostgreSQL и in-memory. Реализованы подписки на новые комментарии (PubSub), пагинация, unit-тесты для всех слоёв.

---

## Стек технологий
- Go 1.24
- gqlgen (GraphQL)
- PostgreSQL
- Docker, Docker Compose
- sqlmock, testify (unit-тесты)

---

## Быстрый старт (Docker)

```sh
git clone https://github.com/dontpanicw/testOzon
cd Test_task_ozon
docker-compose up --build
```

- GraphQL Playground: [http://localhost:8000/](http://localhost:8000/)
- API endpoint: `/query`

---

## Локальный запуск

1. Установите Go 1.24+
2. Установите PostgreSQL (или используйте in-memory)
3. Создайте файл `.env` (пример ниже)
4. Запустите миграции (если используете postgres):
   ```sh
   go run backend/main.go # автоматически применит миграции
   ```
5. Запустите сервер:
   ```sh
   go run backend/main.go
   ```

---

## Переменные окружения

| Переменная      | Описание                                 | Пример значения                                      |
|-----------------|------------------------------------------|------------------------------------------------------|
| STORAGE         | Тип хранилища: `postgres` или `memory`   | postgres                                             |
| DATABASE_URL    | Строка подключения к Postgres            | postgresql://postgres:postgres@localhost:5432/postgres?sslmode=disable |
| MIGRATIONS_PATH | Путь к миграциям                         | ./backend/migrations                                 |

---

## Структура проекта

- `backend/main.go` — точка входа, выбор хранилища, запуск GraphQL
- `backend/internal/domain/` — основные структуры (Post, Comment, User)
- `backend/internal/storage/in-memory/` — in-memory реализация
- `backend/internal/storage/postgres/` — Postgres-реализация
- `backend/internal/service/` — бизнес-логика
- `backend/internal/graphql/` — GraphQL-схема, резолверы, модели
- `backend/internal/pubsub/` — подписки на новые комментарии
- `backend/migrations/` — SQL-миграции для Postgres

---

## Тестирование

- Unit-тесты для всех слоёв (storage, service, graphql):
  ```sh
  go test ./backend/internal/...
  ```
- Для Postgres используются моки (sqlmock), для GraphQL — моки сервисов и pubsub.

---

## Примеры GraphQL-запросов

### Получить все посты
```graphql
query {
  posts {
    edges {
      node {
        id
        title
        commentsCount
      }
    }
  }
}
```

### Создать пост
```graphql
mutation {
  createPost(input: {authorId: "1", title: "Заголовок", body: "Текст", allowComments: true}) {
    id
    title
  }
}
```

### Подписка на новые комментарии
```graphql
subscription {
  commentAdded(postId: "1") {
    id
    body
    authorId
  }
}
```
