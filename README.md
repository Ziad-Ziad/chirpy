# Chirpy API

A small REST API written in Go. Chirpy is a small social platform, where users can create and manage short posts called chirps.

## Overview

The API supports:
- user registration and account updates
- password authentication and hashing with Argon2id
- JWT access tokens (HMAC signed)
- Revokable refresh tokens with expiration
- CRUD of chirps
- filtering chirps by user and sorting by creation time (query params)
- an API-key authenticated webhook for Chirpy upgrades
- request validation and JSON error responses
- a small metrics endpoint and file server

The HTTP layer uses Go's standard library net/http. Database used is PostgreSQL with `database/sql` and SQLC generated code. Schema changes are done with goose migrations.

## Stack
- Go 1.26.2
- `net/http`
- PostgreSQL
- SQLC
- Goose
- Argon2id
- JWT (`github.com/golang-jwt/jwt/v5`)
- UUIDs (`github.com/google/uuid`)

### Database

The application uses postgresql through database/sql. SQL queries are written in sql/queries and compiled with SQLC into typed Go methods.

### Migrations

sql/schema folder contains the Goose migrations used to build the database schema:

```bash
goose postgres DB_URL up
goose postgres DB_URL status
```

### Authentication

Passwords are hashed with Argon2id before being stored.

Login returns two credentials:

- an access JWT valid for one hour by default
- a refresh token stored in postgresql and valid for 60 days (can be revoked)

The JWT contains the user ID as subject and is signed with HS256. Refresh tokens have an expiration time and can be revoked without changing the user's password.

### Authorization

For example, deleting a chirp requires a valid JWT token and also verifies that the authenticated user owns the chirp before deleting it.

## API

API documentation is in the file `API.md`

## Testing

- Argon2id password verification
- valid and invalid JWTs
- wrong signing secrets
- expired tokens
- rejection of a forged JWT using the none algorithm

```bash
go test ./...
```

## Use locally

Create a `.env` file with the values:

`DB_URL="postgres://user:password@localhost:dbPort/chirpy"
PLATFORM="dev"
JWTSECRET=
PAYMENTPROCESSORKEY=`

Then run the migrations and application:

```bash
goose postgres DB_URL up
sqlc generate
go run .
```


## What this project demonstrates

- Designing HTTP handlers
- Working with context and passing it to all sql queries to propagate cancellation and timeouts.
- Writing SQL queries and using SQLC to generate type safe Go boilerplate code with no ORM overhead
- A relational schema with versioned migrations
- Implementing password hashing and token authentication
- handling database errors and HTTP status codes
- writing unit tests for sensitive code
- dealing with simple concurrent state using atomic.Int32