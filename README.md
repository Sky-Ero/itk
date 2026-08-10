# Wallet Service

Сервис для управления кошельками.

### Запуск

```bash
cd deployment
docker compose up --build
```

### API

**POST** `/api/v1/wallet`
```json
{
  "walletId": "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11",
  "operationType": "DEPOSIT",
  "amount": 1000
}
```

**GET** `/api/v1/wallets/{walletId}`

---

### Конкурентность 

Чтобы базу не плющило от локов при 1k RPS на один кошелек, запросы прогоняются через in-memory шардированный воркер пул (`internal/platform/shardedpool`). Запросы к одному `walletId` хэшируются и обрабатываются последовательно в памяти перед записью в Postgres.
Можно было бы поставить лок на БД, но этот вариант шустрее, хотя и проигрывает в универсальности. 

### Тесты

```bash
# Юнит + интеграционный тест конкурентности
go test -v -tags=integration ./...
```
