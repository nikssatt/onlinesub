# Online Subscriptions API

REST-сервис для агрегации данных об онлайн-подписках пользователей.

```sh
cp .env.example .env
docker compose up --build
```

API: `http://localhost:8080`  
Swagger: `http://localhost:8080/swagger/index.html`

```sh
curl -X POST http://localhost:8080/api/v1/subscriptions \
  -H 'Content-Type: application/json' \
  -d '{
    "service_name": "Yandex Plus",
    "price": 400,
    "user_id": "60601fee-2bf1-4721-ae6f-7636e79a0cba",
    "start_date": "07-2025"
  }'
```

```sh
go test ./...
go vet ./...
```
