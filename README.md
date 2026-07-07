# go-notes

A REST API for managing personal notes with JWT authentication.

## Tech Stack

- Go 1.25
- Chi — HTTP router
- PostgreSQL — database
- pgx — PostgreSQL driver
- JWT — authentication
- bcrypt — password hashing

## Getting Started

1. Clone the repository
2. Create a `.env` file in the root directory:

```
DATABASE_URL="your_connection_string"
JWT_SECRET=your_secret_key
```

3. Create the database tables:

```sql
CREATE TABLE users (
    id            SERIAL PRIMARY KEY,
    email         TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL
);

CREATE TABLE notes (
    id      SERIAL PRIMARY KEY,
    user_id INT REFERENCES users(id),
    text    TEXT NOT NULL
);
```

4. Run the server:

```
go run main.go
```

## API Endpoints

### Auth

| Method | URL         | Description              |
|--------|-------------|--------------------------|
| POST   | /register   | Register a new user      |
| POST   | /auth       | Login and get JWT token  |

### Notes (requires Bearer token)

| Method | URL             | Description                  |
|--------|-----------------|------------------------------|
| GET    | /notes          | Get all notes for current user |
| POST   | /notes          | Create a new note            |
| DELETE | /notes/{id}     | Delete a note by ID          |

## Authentication

After login, include the token in every request header:

```
Authorization: Bearer <your_token>
```
