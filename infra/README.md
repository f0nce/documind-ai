# Infrastructure

The root `docker-compose.yml` starts PostgreSQL with pgvector, Redis, durable NATS JetStream, MinIO, Ollama with automatic model initialization, the Go API, the Python AI worker, and the Next.js frontend. Healthchecks gate dependent services so the application does not race infrastructure startup.

PostgreSQL migrations are mounted from `backend/migrations`.
