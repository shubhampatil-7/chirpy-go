# Chirpy

Chirpy is a RESTful social-media backend written in Go. It allows users to create accounts, authenticate with JWTs, publish short messages called **chirps**, browse chirps, update account details, and delete their own posts.

The project uses PostgreSQL for persistence, SQLC for type-safe database access, Argon2id for password hashing, and refresh tokens for session management.

## Features

- User registration and login
- Secure Argon2id password hashing
- JWT access-token authentication
- Long-lived refresh tokens
- Refresh-token revocation
- User email and password updates
- Create, retrieve, filter, sort, and delete chirps
- Chirp ownership checks
- 140-character chirp limit
- Basic profanity filtering
- Chirpy Red account upgrades through a webhook
- Health-check endpoint
- File-server request metrics
- PostgreSQL persistence
- Type-safe SQL queries generated with SQLC

## Tech Stack

- [Go](https://go.dev/)
- [PostgreSQL](https://www.postgresql.org/)
- [SQLC](https://sqlc.dev/)
- [JWT](https://jwt.io/)
- [Argon2id](https://pkg.go.dev/github.com/alexedwards/argon2id)
- [godotenv](https://github.com/joho/godotenv)
- [lib/pq](https://github.com/lib/pq)

## Project Structure

```text
chirpy-go/
├── assets/
├── internal/
│   ├── auth/
│   └── database/
├── sql/
│   ├── queries/
│   └── schema/
├── handlerChrips.go
├── handlerUsers.go
├── json.go
├── main.go
├── metrics.go
├── readiness.go
├── reset.go
├── validateChirp.go
├── sqlc.yaml
├── go.mod
└── go.sum
```

## Prerequisites

Before running the project, install:

- Go 1.25 or later
- PostgreSQL
- SQLC, when regenerating database code
- A PostgreSQL migration tool such as Goose

## Getting Started

### 1. Clone the repository

```bash
git clone https://github.com/shubhampatil-7/chirpy-go.git
cd chirpy-go
```

### 2. Install dependencies

```bash
go mod download
```

### 3. Create a PostgreSQL database

```sql
CREATE DATABASE chirpy;
```

### 4. Configure environment variables

Create a `.env` file in the project root:

```env
DB_URL=postgres://postgres:password@localhost:5432/chirpy?sslmode=disable
JWT_SECRET=replace-with-a-secure-random-secret
POLKA_KEY=replace-with-your-polka-api-key
```

| Variable | Description |
|---|---|
| `DB_URL` | PostgreSQL connection string |
| `JWT_SECRET` | Secret used to sign and verify JWT access tokens |
| `POLKA_KEY` | API key used to authenticate Chirpy Red webhook requests |

Do not commit the `.env` file or expose these values publicly.

### 5. Run database migrations

The migration files are located in `sql/schema`.

Using Goose:

```bash
goose -dir sql/schema postgres "$DB_URL" up
```

To roll back the most recent migration:

```bash
goose -dir sql/schema postgres "$DB_URL" down
```

### 6. Generate database code

Run this command after modifying files in `sql/queries` or `sql/schema`:

```bash
sqlc generate
```

### 7. Start the server

```bash
go run .
```

The API will be available at:

```text
http://localhost:8080
```

Static files are served from:

```text
http://localhost:8080/app/
```

## Authentication

Protected endpoints expect a JWT access token:

```http
Authorization: Bearer <access_token>
```

Refresh-token endpoints use:

```http
Authorization: Bearer <refresh_token>
```

The Chirpy Red webhook expects:

```http
Authorization: ApiKey <polka_api_key>
```

## API Endpoints

### Health and Administration

| Method | Endpoint | Authentication | Description |
|---|---|---|---|
| `GET` | `/api/healthz` | None | Check whether the API is running |
| `GET` | `/admin/metrics` | None | View file-server request metrics |
| `POST` | `/admin/reset` | None | Reset development data |

### Users and Authentication

| Method | Endpoint | Authentication | Description |
|---|---|---|---|
| `POST` | `/api/users` | None | Create a user |
| `POST` | `/api/login` | None | Log in and receive access and refresh tokens |
| `POST` | `/api/refresh` | Refresh token | Generate a new access token |
| `POST` | `/api/revoke` | Refresh token | Revoke a refresh token |
| `PUT` | `/api/users` | Access token | Update the authenticated user's email and password |

### Chirps

| Method | Endpoint | Authentication | Description |
|---|---|---|---|
| `POST` | `/api/chirps` | Access token | Create a chirp |
| `GET` | `/api/chirps` | None | Retrieve chirps |
| `GET` | `/api/chirps/{id}` | None | Retrieve a chirp by ID |
| `DELETE` | `/api/chirps/{chirpID}` | Access token | Delete an owned chirp |

### Webhooks

| Method | Endpoint | Authentication | Description |
|---|---|---|---|
| `POST` | `/api/polka/webhooks` | Polka API key | Upgrade a user to Chirpy Red |

## API Usage

### Create a user

```bash
curl -X POST http://localhost:8080/api/users \
  -H "Content-Type: application/json" \
  -d '{
    "email": "user@example.com",
    "password": "secure-password"
  }'
```

### Log in

```bash
curl -X POST http://localhost:8080/api/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "user@example.com",
    "password": "secure-password"
  }'
```

### Refresh an access token

```bash
curl -X POST http://localhost:8080/api/refresh \
  -H "Authorization: Bearer <refresh-token>"
```

### Revoke a refresh token

```bash
curl -X POST http://localhost:8080/api/revoke \
  -H "Authorization: Bearer <refresh-token>"
```

### Update a user

```bash
curl -X PUT http://localhost:8080/api/users \
  -H "Authorization: Bearer <access-token>" \
  -H "Content-Type: application/json" \
  -d '{
    "email": "new-email@example.com",
    "password": "new-secure-password"
  }'
```

### Create a chirp

```bash
curl -X POST http://localhost:8080/api/chirps \
  -H "Authorization: Bearer <access-token>" \
  -H "Content-Type: application/json" \
  -d '{
    "body": "Hello from Chirpy!"
  }'
```

A chirp must be no longer than 140 characters.

The following words are replaced with `****`:

- `kerfuffle`
- `sharbert`
- `fornax`

### Get all chirps

```bash
curl http://localhost:8080/api/chirps
```

Sort newest first:

```bash
curl "http://localhost:8080/api/chirps?sort=desc"
```

### Filter chirps by author

```bash
curl "http://localhost:8080/api/chirps?author_id=<user-uuid>"
```

Filtering and sorting can be combined:

```bash
curl "http://localhost:8080/api/chirps?author_id=<user-uuid>&sort=desc"
```

### Get a chirp by ID

```bash
curl http://localhost:8080/api/chirps/<chirp-uuid>
```

### Delete a chirp

```bash
curl -X DELETE http://localhost:8080/api/chirps/<chirp-uuid> \
  -H "Authorization: Bearer <access-token>"
```

Only the user who created the chirp can delete it.

### Upgrade a user to Chirpy Red

```bash
curl -X POST http://localhost:8080/api/polka/webhooks \
  -H "Authorization: ApiKey <polka-api-key>" \
  -H "Content-Type: application/json" \
  -d '{
    "event": "user.upgraded",
    "data": {
      "user_id": "<user-uuid>"
    }
  }'
```

## Testing

```bash
go test ./...
```

Run tests with verbose output:

```bash
go test -v ./...
```

## Building

```bash
go build -o chirpy .
```

Run the compiled binary:

```bash
./chirpy
```

## Development Commands

Format the source code:

```bash
go fmt ./...
```

Run static analysis:

```bash
go vet ./...
```

Regenerate SQLC code:

```bash
sqlc generate
```

## Security Notes

- Store `JWT_SECRET`, `POLKA_KEY`, and database credentials securely.
- Use a long, randomly generated JWT secret.
- Never commit `.env` files.
- Use HTTPS in production.
- Restrict administrative endpoints before production use.
- Use a restricted database account instead of a PostgreSQL superuser.

## Current Limitations

Before production use, consider adding:

- Request rate limiting
- Stricter input validation
- Structured logging
- Integration tests
- CORS configuration
- Administrative endpoint authentication
- OpenAPI or Swagger documentation
- Containerized development and deployment
- Graceful server shutdown

## Contributing

1. Fork the repository.
2. Create a feature branch:

   ```bash
   git checkout -b feature/my-feature
   ```

3. Commit your changes:

   ```bash
   git commit -m "Add my feature"
   ```

4. Push the branch:

   ```bash
   git push origin feature/my-feature
   ```

5. Open a pull request.

## Author

Created by [Shubham Patil](https://github.com/shubhampatil-7).
