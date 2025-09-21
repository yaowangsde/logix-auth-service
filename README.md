# logix-auth-service (Go)

Enterprise-ready authentication microservice with JWT access tokens and rotating refresh tokens.

## Quick Start

```bash
cp .env.example .env
# export required secrets if not using .env loader (this app reads from env)
export JWT_ACCESS_SECRET=change-me
export JWT_REFRESH_SECRET=change-me-too
go run ./cmd/server
```

### With Docker
```bash
docker compose up --build
```

### Endpoints
- `POST /v1/auth/register` – `{ email, password }`
- `POST /v1/auth/login` – `{ email, password }` → `{ accessToken, expiresIn }` + `Set-Cookie: logix_refresh`
- `POST /v1/auth/refresh` – reads `logix_refresh` cookie → new `{ accessToken }`
- `POST /v1/auth/logout` – revokes session and clears cookie
- `GET /v1/health`

### Notes
- Access token in `Authorization: Bearer …`
- Refresh token httpOnly cookie scoped to `/v1/auth`
- Passwords hashed with Argon2id
