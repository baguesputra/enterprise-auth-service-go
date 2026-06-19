# Enterprise Auth Service Go

Authentication service built with:

- Golang
- Gin
- PostgreSQL
- Redis
- Docker

## Features

- Register
- Login
- JWT Authentication
- Refresh Token
- Forgot Password
- Email Verification
- RBAC

## Environment Variables

Copy:

```bash
cp .env.example .env
```

Required variables:

- APP_PORT
- DB_HOST
- DB_PORT
- DB_USER
- DB_PASSWORD
- DB_NAME
- REDIS_HOST
- REDIS_PORT
- JWT_SECRET