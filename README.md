# Go Starter Kit

A production-ready REST API starter kit built with Golang, Fiber v3 framework, PostgreSQL, and SQLC.

## Features

* 🔐 **JWT + RBAC Authentication** - Role-based access control with JWT token & refresh token
* 🗄️ **PostgreSQL + SQLC** - Type-safe database queries with auto-generated Go code
* ⚡ **Redis Caching** - Fast caching and session management with Redis
* 📊 **Sentry Monitoring** - Real-time error tracking and performance monitoring
* 💳 **Midtrans Payment** - QRIS payment gateway integration with webhook notification
* ☁️ **Cloudflare R2 / MinIO Storage** - Object storage for file uploads
* 🔌 **WebSocket** - Real-time bidirectional communication
* 📝 **Swagger / OpenAPI** - Auto-generated API documentation
* 🐳 **Podman Ready** - Containerized deployment with Podman
* 🔒 **Rate Limiting** - Configurable rate limiting per endpoint
* 🔄 **Database Migration** - Versioned database migrations

## Tech Stack

![Go](https://img.shields.io/badge/Go-1.24-00ADD8?style=for-the-badge&logo=go&logoColor=white)
![PostgreSQL](https://img.shields.io/badge/PostgreSQL-15-316192?style=for-the-badge&logo=postgresql&logoColor=white)
![Fiber](https://img.shields.io/badge/Fiber-v3-008ECF?style=for-the-badge&logo=echo&logoColor=white)
![Redis](https://img.shields.io/badge/Redis-7-DC382D?style=for-the-badge&logo=redis&logoColor=white)
![Sentry](https://img.shields.io/badge/Sentry-monitoring-362D59?style=for-the-badge&logo=sentry&logoColor=white)
![WebSocket](https://img.shields.io/badge/WebSocket-enabled-010101?style=for-the-badge&logo=socketdotio&logoColor=white)
![JWT](https://img.shields.io/badge/JWT+RBAC-auth-000000?style=for-the-badge&logo=jsonwebtokens&logoColor=white)
![SQLC](https://img.shields.io/badge/SQLC-generated-4479A1?style=for-the-badge&logo=postgresql&logoColor=white)
![Podman](https://img.shields.io/badge/Podman-892CA0?style=for-the-badge&logo=podman&logoColor=white)
![Swagger](https://img.shields.io/badge/Swagger-OpenAPI-85EA2D?style=for-the-badge&logo=swagger&logoColor=black)

## Installation

1. **Clone the repository**

```bash
cd fibo-stater
```

2. **Copy environment file**

```bash
cp .env.example .env
```

3. **Edit `.env` file and set your configuration**

```env
# See Configuration section below
```

4. **Start infrastructure services (PostgreSQL, Redis, MinIO)**

```bash
podman-compose up -d
```

5. **Create MinIO bucket**

```bash
# Open MinIO Console
http://localhost:9001

# Login with your R2_ACCESS_KEY and R2_SECRET_KEY
# Go to Buckets → Create Bucket → enter your R2_BUCKET name → Create
```

6. **Install Go dependencies**

```bash
make install
```

7. **Create migration file**

```bash
make migrate-create name=create_table_users
```

8. **Run migration**

```bash
make migrate-up
```

9. **Run the server**

```bash
make dev
```

10. **Swagger documentation**

```text
http://localhost:8000/docs/index.html
```

## Podman Commands

| Command | Description |
|---------|-------------|
| `podman-compose up -d` | Start all services in background |
| `podman-compose down` | Stop and remove all containers |
| `podman-compose down -v` | Stop containers and remove volumes |
| `podman-compose ps` | List running containers |
| `podman-compose logs -f` | Follow logs from all containers |
| `podman-compose logs -f <service>` | Follow logs from specific service (e.g. `minio`, `redis`) |
| `podman-compose restart <service>` | Restart a specific service |

## Environment Example

```env
# Server
APP_ENV=development
APP_NAME=go-starter
APP_PORT=8000
COOKIE_DOMAIN=
WEB_FRONTEND_CROSS_ORIGIN=false

# Database
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=password
DB_NAME=
DB_SSLMODE=disable
DB_MAX_OPEN_CONNECTIONS=10
DB_MAX_IDLE_CONNECTIONS=2
DB_MAX_LIFETIME_MINUTES=10

# JWT
JWT_SECRET=your-jwt-secret-here
JWT_DURATION_HOURS=24
JWT_REFRESH_DURATION_DAYS=7
JWT_ISSUER=fibo

# Storage (MinIO local)
R2_ACCOUNT_ID=local
R2_ACCESS_KEY=minioadmin
R2_SECRET_KEY=minioadmin
R2_BUCKET=fibo
R2_ENDPOINT=localhost:9000
R2_PUBLIC_DOMAIN=http://localhost:9000/fibo
R2_EXPIRY_SECONDS=3600
R2_USE_SSL=false

# Midtrans
MIDTRANS_SERVER_KEY=SB-Mid-server-xxxxxxxxxxxx
MIDTRANS_IS_PROD=false

# Redis
REDIS_HOST=localhost
REDIS_PORT=6379
REDIS_PASSWORD=
REDIS_DB=0
```

## License

MIT License

## Support

For issues and questions, please open an issue on GitHub.