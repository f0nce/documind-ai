docker compose up --build# DocuMind AI — Full-Stack AI Document Workflow Platform

DocuMind AI is a full-stack AI-powered document workflow platform built with Next.js, Go, Python FastAPI, PostgreSQL, pgvector, Redis, NATS, and Docker. It allows users to upload documents, process them asynchronously, generate AI summaries, chat with documents using RAG, and search across their knowledge base.

No OpenAI API required. No paid AI API required. The project can run fully locally.

This project uses local AI models through Ollama and Sentence Transformers. It does not require paid external AI APIs. Performance and answer quality depend on your hardware and selected model.

## Architecture

```mermaid
flowchart LR
  Frontend["Frontend Next.js"] --> Backend["Go Backend API"]
  Backend --> Postgres["PostgreSQL + pgvector"]
  Backend --> NATS["NATS"]
  Backend --> MinIO["MinIO"]
  Backend --> Worker["Python AI Worker"]
  NATS --> Worker
  Worker --> Ollama["Local Ollama LLM"]
  Worker --> ST["Local embeddings model"]
  Worker --> Postgres
  Worker --> MinIO
```

## Tech Stack

- Frontend: Next.js, TypeScript, Tailwind CSS, shadcn-style components, TanStack Query, Zustand, React Hook Form, Zod, Axios.
- Backend: Go, Chi, PostgreSQL, pgvector, MinIO, NATS, JWT, bcrypt, clean internal packages.
- AI Worker: Python FastAPI, Ollama, Sentence Transformers, PDF/DOCX/TXT parsing, chunking, RAG.
- Infrastructure: Docker Compose, PostgreSQL with pgvector, NATS JetStream, MinIO, Ollama, plus a provisioned Redis service for optional caching/rate limiting. Core correctness does not depend on Redis.

## Features

- Register, login, JWT protected routes, logout.
- Workspace creation and role model: owner, admin, member, viewer.
- Upload PDF, DOCX, and TXT documents.
- Durable async processing through NATS JetStream.
- File storage in MinIO.
- Local embeddings stored in PostgreSQL pgvector.
- Local document summaries generated with Ollama.
- Document chat with retrieved sources.
- Global semantic search across indexed documents.
- Dashboard, activity feed, admin overview, settings, and Swagger/OpenAPI stub.

## Local AI Defaults

Recommended default for a normal laptop:

- Chat model: `llama3.2:3b`
- Embedding model: `sentence-transformers/all-MiniLM-L6-v2`
- Vector dimension: `384`

Recommended stronger setup:

- Chat model: `mistral:7b` or `qwen2.5:7b`
- Embedding model: `all-minilm` when using Ollama with the default `vector(384)` schema

## Setup

Copy the example environment if you want to customize values:

```bash
cp .env.example .env
```

Start the base services and Ollama:

```bash
docker compose up -d postgres redis nats minio ollama
```

Pull the local chat model:

```bash
ollama pull llama3.2:3b
```

When running the complete Compose stack, `ollama-init` performs this pull automatically and stores the model in `ollama_data`. If you only have Docker installed, use `docker compose run --rm ollama-init` instead of the host CLI command.

If you switch `EMBEDDINGS_PROVIDER=ollama`, also pull an embedding model:

```bash
ollama pull all-minilm
```

Build and run the whole platform:

```bash
docker compose up --build
```

The `migrate` service applies every SQL migration with `ON_ERROR_STOP=1` before the backend and worker start, including when an existing `postgres_data` volume is reused.

To load a customized `.env` file into the backend and worker, run with `ENV_FILE=.env docker compose up --build`. The default remains `.env.example` for a zero-configuration local start.

Open:

```txt
http://localhost:3000
```

## Environment Variables

The default AI section is:

```env
LLM_PROVIDER=ollama
OLLAMA_BASE_URL=http://ollama:11434
OLLAMA_CHAT_MODEL=llama3.2:3b

EMBEDDINGS_PROVIDER=sentence_transformers
SENTENCE_TRANSFORMERS_MODEL=sentence-transformers/all-MiniLM-L6-v2
OLLAMA_EMBEDDING_MODEL=all-minilm
EMBEDDING_DIMENSIONS=384
```

The worker supports two embedding modes:

- `sentence_transformers`, the default lightweight local mode.
- `ollama`, which calls Ollama `/api/embed`.

The bundled database schema is fixed at 384 dimensions, so the default Ollama embedding model is `all-minilm`. Changing to a model with a different output size requires a matching vector-dimension migration.

The default Sentence Transformers model is downloaded into the AI worker image during `docker compose build`; runtime inference then uses offline mode. Building the image and initially pulling Ollama models require network access, but document data and inference never leave the local stack.

## Security model

- Every document, chat, search, dashboard, activity, and workspace-member query is scoped through `workspace_members`.
- Owners and admins manage members; owners, admins, and members may upload or edit; viewers are read-only.
- Admin endpoints require `users.is_admin=true`.
- Refresh tokens are hashed in PostgreSQL, rotated on refresh, and revoked on logout.

## API Overview

- `POST /api/auth/register`
- `POST /api/auth/login`
- `POST /api/auth/refresh`
- `POST /api/auth/logout`
- `GET /api/me`
- `POST /api/workspaces`
- `GET /api/workspaces`
- `POST /api/documents/upload`
- `GET /api/documents`
- `GET /api/documents/:id`
- `POST /api/documents/:id/chat`
- `GET /api/documents/:id/messages`
- `POST /api/search`
- `GET /api/dashboard/stats`
- `GET /api/activity`
- `GET /swagger/doc.json`

## Database Schema Overview

Core tables:

- `users`
- `workspaces`
- `workspace_members`
- `documents`
- `document_chunks` with `embedding vector(384)`
- `chat_sessions`
- `chat_messages`
- `ai_requests`
- `activity_logs`
- `api_keys`

## Screenshots

Add portfolio screenshots here:

- Landing page
- Dashboard
- Document upload
- Document detail with summary
- Chat with citations
- Semantic search

## Development Phases

The repository follows the requested phased structure:

1. Project setup and health endpoints.
2. Auth and workspace roles.
3. Document upload and MinIO storage.
4. Async processing with NATS.
5. Local summary and embeddings.
6. RAG chat with sources.
7. Global semantic search and dashboard.
8. Polish, docs, tests, and CI.

## Roadmap

- Add refresh token persistence and rotation.
- Enforce workspace permissions on every handler.
- Add invitation emails and member onboarding.
- Expand OpenAPI coverage with generated schemas.
- Add Playwright end-to-end tests.
- Add background retry/dead-letter handling for failed processing jobs.
