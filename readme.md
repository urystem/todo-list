# 📌 ToDo List Service (Go + PostgreSQL + JWT)
Простой **REST API** сервис для управления задачами, с регистрацией пользователей, авторизацией и защитой JWT.

---

## 🚀 Возможности
Пользователи
- Регистрация — `POST /register`
- Авторизация — `POST /login`
- Получение JWT токена
- Все операции с задачами доступны только авторизованным пользователям

Задачи
- Создать задачу — `POST /task`
- Получить список задач текущего пользователя — `GET /tasks`
- Изменить статус задачи:
    - Начать выполнение — `POST /tasks/{id}/start`
    - Завершить — `POST /tasks/{id}/complete`
- Удалить задачу — `DELETE /tasks/{id}`

---
## 📦 Технологии
- Go 1.22 + PostgreSQL
- JWT авторизация
- pgx + sql (без ORM)
- Middleware для валидации токена
- Docker + docker-compose
- slogger (json format)
- Graceful shutdown

---
## 🏁 Запуск (Docker)
```bash
docker-compose up --build
```

Это поднимет три контейнера:

1. db — PostgreSQL

2. migrate — применяет миграции базы данных

3. todo — ваш Go-сервис


---
## 🔐 Авторизация
Каждый запрос(кроме auth) к защищённым эндпоинтам должен иметь:

```make
Authorization: Bearer <token>
```

Токен возвращается после входа или регистрации.

## 📡 API Endpoints
### 1. Регистрация

`POST /register`

Пример запроса:
```json
{
  "username": "alices",
  "email": "alices@example.com",
  "password": "secret123"
}
```

Пример ответа:
```json
{
  "ID": 1,
  "Token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
}
```

---
### 2. Авторизация
`POST /login`
Использует те же поля email + password.

Пример запроса:
```json
{
  "email": "alices@example.com",
  "password": "secret123"
}
```
Пример ответа:
```json
{
  "ID": 1,
  "Token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
}
```

## 📝 Работа с задачами (требует JWT)
### 3. Создать задачу
`POST /task`

Пример тела запроса:

```json
{
  "title": "Buy coffee beans",
  "description": "500g Colombia Supremo"
}
```

Ответ:
```json
{
  "id": 12,
  "message": ...
}
```

### 4. Получить список задач
`GET /tasks`
Пример ответа:
```json
[
  {
    "id": 12,
    "title": "Buy coffee beans",
    "description": "500g Colombia Supremo",
    "status": "new",
    "created_at": "2026-01-07T10:12:44Z"
  }
]
```

### 5-6-7. Начать выполнение задачи, Завершить задачу, Удалить задачу
`POST /tasks/{id}/start`

`POST /tasks/{id}/complete`

`DELETE /tasks/{id}`

Пример ответа:
```json
{
  "id": 12,
  "message": ...
}
```
