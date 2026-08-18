# API Documentation

## Base URL

```text
http://localhost:8080
```

## Header for POST/PUT methods expects json data
```http
Content-Type: application/json
```

JSON errors use the following shape:

```json
{
  "error": "description"
}
```

## Authentication

- Access tokens are JWT tokens HMAC signed. 

- Refresh tokens are random hex values. 


# Endpoints

## Health

### `GET /healthz`

Returns a simple health response.

### Response: `200 OK`

```text
ok
```

## Metrics

### `GET /metrics`

Returns the number of requests that were sent to /app/

### Response: `200 OK`

```text
Hits: int
```

### `POST /reset`

Resets the hit counter to zero.

### Response: `200 OK`

```text
Counter reset successfully
```

## Chirp validation

### `POST /api/validate_chirp`

Validates a chirp body and replaces profane words with ****.

*The handler rejects bodies longer than 140 characters.*

### Request body

```json
{
  "body": "This is a chirp"
}
```

### Response: `200 OK`

```json
{
  "valid": "This is a chirp"
}
```

# Users and authentication

## Create user

### `POST /api/users`

Creates a new user and stores an Argon2id hashed password.

### Request body

```json
{
  "email": "user@example.com",
  "password": "password123"
}
```

### Response: `201 Created`

```json
{
  "id": "42d8513c-7305-4507-aebd-cf5d12513bed",
  "created_at": "2026-08-17T00:00:00Z",
  "updated_at": "2026-08-17T00:00:00Z",
  "email": "user@example.com"
}
```

---

## Update authenticated user

### `PUT /api/users`

Updates the email and password of the user.

### Headers

```http
Authorization: Bearer accessToken
Content-Type: application/json
```

### Request body

```json
{
  "email": "new@example.com",
  "password": "new-password"
}
```

*Both fields are required.*

### Response: `204 No Content`

---

## Login

### `POST /api/login`

Authenticates a user and returns a JWT token and a new refresh token.

### Request body

```json
{
  "email": "user@example.com",
  "password": "password123"
}
```

Optional access token lifetime (default 1 hour):

```json
{
  "email": "user@example.com",
  "password": "password123",
  "expires_in_seconds": 900
}
```

### Response: `200 OK`

```json
{
  "id": "42d8513c-7305-4507-aebd-cf5d12513bed",
  "created_at": "2026-08-17T00:00:00Z",
  "updated_at": "2026-08-17T00:00:00Z",
  "email": "user@example.com",
  "token": "",
  "refresh_token": ""
}
```

The refresh token expires after 60 days.

---

## Refresh access token

### `POST /api/refresh`

Created a new refresh token

### Headers

```http
Authorization: Bearer refreshToken
```

### Response: `200 OK`

```json
{
  "token": ""
}
```

## Revoke refresh token

### `POST /api/revoke`

### Headers

```http
Authorization: Bearer refreshToken
```

### Response: `204 No Content`

---

# Chirps

## Create chirp

### `POST /api/chirps`

Creates a chirp for the authenticated user.

### Headers

```http
Authorization: Bearer accessToken
Content-Type: application/json
```

### Request body

```json
{
  "body": "string"
}
```

### Response — `201 Created`

```json
{
  "id": "string",
  "body": "string",
  "user_id": "string"
}
```

---

## List chirps

### `GET /api/chirps`

Returns chirps. By default, all chirps are returned in ascending order by created at.

### Query parameters

#### `user_id`

Optional user id used to filter chirps by user.

```text
GET /api/chirps?user_id=42d8513c-7305-4507-aebd-cf5d12513bed
```

#### `sort`

```text
sort=asc
sort=desc
```

### Examples

```text
GET /api/chirps
GET /api/chirps?sort=desc
GET /api/chirps?user_id=42d8513c-7305-4507-aebd-cf5d12513bed&sort=desc
```

### Response — `200 OK`

```json
[
  {
    "id": "string",
    "body": "string",
    "user_id": "string",
    "created_at":"string",
    "updated_at": "string"
  }
]
```

---

## Get chirp

### `GET /api/chirps/{chirpID}`

Returns a single chirp by id.

### Example

```text
GET /api/chirps/c4f6d9b7-2d1c-4db8-8f6b-5f7f5a8d8b2c
```

### Response: `200 OK`

```json
{
  "id": "string",
  "body": "string",
  "user_id": "string"
}
```

---

## Delete chirp

### `DELETE /api/chirps/{chirpId}`

Deletes the chirp of the authenticated user.

### Headers

```http
Authorization: Bearer accessToken
```

### Response: `204 No Content`

# Admin

## Reset users

### `POST /admin/reset`

Deletes all users. *The database uses cascading deletes so related chirps and refresh tokens are deleted too.*

This endpoint is restricted to development mode.

```env
PLATFORM="dev"
```

### Response: `200 OK`

```text
Users reset successfully!
```