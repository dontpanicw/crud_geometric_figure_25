# Geometry Figure

Курсовой проект по дисциплине «Клиент-серверные приложения».

Тема: «Геометрическая фигура».

Автор: Чечетин Валерий Владимирович, БИВТ-24-4.

## Запуск

```bash
cd Source
go run ./cmd/server
```

После запуска приложение доступно по адресу:

```text
http://localhost:3000
```

Сервер написан на Go с использованием стандартной библиотеки `net/http` без внешних зависимостей. Клиентская часть реализована как React SPA; production-сборки React 18 и ReactDOM подключены локально из `public/vendor`.

## Основные API

```text
POST   /api/auth/login
POST   /api/auth/register
GET    /api/auth/me
POST   /api/auth/logout
GET    /users
GET    /users/:id
POST   /users
GET    /api/categories
POST   /api/categories
PUT    /api/categories/:id
DELETE /api/categories/:id
GET    /api/figures
POST   /api/figures
PUT    /api/figures/:id
DELETE /api/figures/:id
GET    /api/calculations
POST   /api/calculations
GET    /api/stats
```

Данные приложения хранятся в памяти процесса Go-сервера и сбрасываются после перезапуска.

## Авторизация и управление доступом

Для входа используется `POST /api/auth/login`. Сервер проверяет пароль по хешу PBKDF2-HMAC-SHA256 с индивидуальной солью и возвращает токен сессии. Токен передается в защищенные запросы через HTTP-заголовок `X-Auth-Token`.

```text
viewer - чтение данных
editor - изменение фигур и расчетов
admin  - полный доступ
```

В клиентском интерфейсе токен сохраняется в `localStorage`, а роль берется из авторизованного пользователя.

Демонстрационные учетные записи:

```text
valeriy.chechetin@example.com / admin123
anna.geo@example.com / editor123
viewer@example.com / viewer123
```
