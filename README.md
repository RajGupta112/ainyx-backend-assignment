# User API - Go Backend Assignment

A RESTful API built using GoFiber to manage users with Name and Date of Birth (DOB).  
The API calculates user age dynamically using Go's time package.

## 🚀 Tech Stack

- Go
- Fiber
- PostgreSQL
- SQLC
- Uber Zap Logger
- go-playground/validator
- Docker

---

## 📂 Project Structure

```
.
├── cmd
│   └── server
│       └── main.go
│
├── config
│
├── db
│   ├── migrations
│   └── sqlc
│
├── internal
│   ├── handler
│   ├── repository
│   ├── service
│   ├── routes
│   ├── middleware
│   ├── models
│   └── logger
│
├── Dockerfile
├── docker-compose.yml
└── README.md
```

---

# Features

- Create user
- Get user by ID
- Get all users
- Update user
- Delete user
- Dynamic age calculation
- Input validation
- Request logging
- Docker support
---

# Database Schema

Table: users

```sql
CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    name TEXT NOT NULL,
    dob DATE NOT NULL
);
```

---

# API Endpoints

## Create User

POST

```
/users
```

Request:

```json
{
  "name": "Raj",
  "dob": "2000-01-01"
}
```

Response:

```json
{
  "id":1,
  "name":"Raj",
  "dob":"2000-01-01"
}
```

---

## Get User

GET

```
/users/:id
```

Response:

```json
{
  "id":1,
  "name":"Raj",
  "dob":"2000-01-01",
  "age":26
}
```

---

## Get All Users

GET

```
/users
```

Response:

```json
[
 {
  "id":1,
  "name":"Raj",
  "dob":"2000-01-01",
  "age":26
 }
]
```

---

## Update User

PUT

```
/users/:id
```

Request:

```json
{
 "name":"Raj Updated",
 "dob":"1999-05-10"
}
```

---

## Delete User

DELETE

```
/users/:id
```

Response:

```
204 No Content
```

---

# Run Locally

## Clone repository

```bash
git clone <your-repo-url>

cd user-api
```

---

## Install dependencies

```bash
go mod download
```

---

## Setup environment

Create `.env`

Example:

```env
DATABASE_URL=postgres://userapi:password@localhost:5432/userdb
PORT=8080
```

---

## Run application

```bash
go run cmd/server/main.go
```

Server:

```
http://localhost:8080
```

---

# Run using Docker

Build and start:

```bash
docker-compose up --build
```

API:

```
http://localhost:8080
```

Stop:

```bash
docker-compose down
```

---

# Testing API

Example:

Create user:

```bash
curl -X POST http://localhost:8080/users \
-H "Content-Type: application/json" \
-d '{"name":"Raj","dob":"2000-01-01"}'
```

---

# Logging

Application uses Uber Zap logger.

Example:

```
request completed
method=POST
path=/users
duration=0.02s
```

---

# Author

Raj Gupta
