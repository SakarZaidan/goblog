# GoBlog — REST API Backend B-02

A production-grade blog REST API built with Go's standard library.

## Features

- User registration and login (JWT Authentication)
- CRUD operations for blog posts
- Authorization checks (only authors can modify their posts)
- Pagination and filtering for posts
- Structured logging
- PostgreSQL persistence
- Database migrations

## Getting Started

### Prerequisites

- Go 1.22+
- Docker and Docker Compose
- `golang-migrate` CLI (optional, for manual migrations)

### Setup

1. Clone the repository
2. Create a `.env` file based on the provided configuration:
   ```env
   POSTGRES_USER=user
   POSTGRES_PASSWORD=password
   POSTGRES_DB=goblog
   PORT=8080
   JWT_SECRET=your_secret_key
   DATABASE_URL=postgres://user:password@localhost:5432/goblog?sslmode=disable
   ```
3. Start the database:
   ```bash
   make docker-up
   ```
4. Run migrations:
   ```bash
   make migrate-up
   ```
5. Run the application:
   ```bash
   make run
   ```

## API Endpoints

### Auth
- `POST /auth/register` - Register a new user
- `POST /auth/login` - Login and get JWT token

### Posts
- `GET /posts` - List posts (supports `offset`, `limit`, `author_id`, `published` query params)
- `GET /posts/{id}` - Get post by ID
- `POST /posts` - Create a new post (Auth required)
- `PUT /posts/{id}` - Update a post (Auth required, Author only)
- `DELETE /posts/{id}` - Delete a post (Auth required, Author only)

### Misc
- `GET /health` - Health check
