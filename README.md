# Book Service

Educational backend service for managing books, users and libraries.

## Stack

- Go
- Fiber v2
- Uber FX
- sqlx
- PostgreSQL
- Docker

## Features

- Book CRUD
- User registration
- Email validation
- Duplicate email handling
- Library creation
- Foreign keys between users and libraries
- `ON DELETE CASCADE` for user libraries
- Transactional library creation
- HTTP request logging middleware
