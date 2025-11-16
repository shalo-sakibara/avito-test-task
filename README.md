# PR Reviewer Assignment Service

Микросервис для автоматического назначения ревьюеров на Pull Request'ы.

## Описание

Сервис автоматически назначает ревьюеров на PR из команды автора, позволяет выполнять переназначение ревьюверов и получать список PR'ов, назначенных конкретному пользователю, а также управлять командами и активностью пользователей.


## Быстрый старт

### Запуск через Docker Compose

```bash
docker-compose up
```

Сервис будет доступен на `http://localhost:8080`

### Локальный запуск

1. Убедитесь, что PostgreSQL запущен и доступен
2. Установите зависимости:
```bash
go mod download
```

3. Запустите сервис:
```bash
make run
# или
go run main.go
```

По умолчанию сервис использует:
- Порт: `8080`
- База данных: `postgres://postgres:postgres@localhost:5432/avito_task?sslmode=disable`

Переменные окружения:
- `PORT` - порт сервиса (по умолчанию 8080)
- `DATABASE_URL` - строка подключения к PostgreSQL

## API Endpoints


### Команды

- `POST /team/add` - Создать команду с участниками (создаёт/обновляет пользователей)
  ```json
  {
    "team_name": "backend",
    "members": [
      {
        "user_id": "u1",
        "username": "Alice",
        "is_active": true
      },
      {
        "user_id": "u2",
        "username": "Bob",
        "is_active": true
      }
    ]
  }
  ```

- `GET /team/get?team_name={team_name}` - Получить команду с участниками

### Пользователи

- `POST /users/setIsActive` - Установить флаг активности пользователя
  ```json
  {
    "user_id": "u1",
    "is_active": false
  }
  ```

- `GET /users/getReview?user_id={user_id}` - Получить PR'ы, где пользователь назначен ревьювером

### Pull Requests

- `POST /pullRequest/create` - Создать PR (автоматически назначаются ревьюеры)
  ```json
  {
    "pull_request_id": "pr-1001",
    "pull_request_name": "Add search",
    "author_id": "u1"
  }
  ```

- `POST /pullRequest/merge` - Смержить PR 
  ```json
  {
    "pull_request_id": "pr-1001"
  }
  ```

- `POST /pullRequest/reassign` - Переназначить ревьюера
  ```json
  {
    "pull_request_id": "pr-1001",
    "old_user_id": "u2"
  }
  ```

Ошибки возвращаются в формате:
```json
{
  "error": {
    "code": "ERROR_CODE",
    "message": "Error message"
  }
}
```


## Структура проекта

```
.
├── main.go                 
├── internal/
│   ├── config/            
│   ├── database/          
│   ├── handlers/          
│   ├── models/            
│   ├── repository/        
│   └── service/           
├── Dockerfile
├── docker-compose.yml
├── Makefile
└── README.md
```


## Тестирование

Для запуска тестов:
```bash
make test
```

## Сборка

```bash
make build
```

Бинарный файл будет создан в `bin/main`

## Остановка сервиса

```bash
docker-compose down
```

Для удаления данных БД:
```bash
docker-compose down -v
```

