Handler
 → Validate request
 → Service generate short code
 → Repository save DB
 → Return short URL

Client
   ↓
Handler
   ↓
Service (logic + cache)
   ↓
Repository (DB access)
   ↓
Postgres

Chạy build DEV
docker compose -f docker-compose.dev.yml up --build

Run Dev
docker compose -f docker-compose.dev.yml up -d