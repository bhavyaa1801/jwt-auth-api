# JWT Authentication API (Go)

A lightweight JWT Authentication REST API built using the Go standard library to understand authentication from first principles.

This project focuses on implementing user authentication without using web frameworks like Gin or Fiber.

---

## Features

- User Registration
- User Login
- Password Hashing (bcrypt)
- JWT Authentication
- Authentication Middleware
- Protected Profile Endpoint
- JSON Request/Response
- In-Memory User Storage
- Clean Project Structure

---

## Project Structure
![alt text](image.png)
```
jwt-auth-api/

├── main.go
├── handlers.go
├── middleware.go
├── auth.go
├── models.go
├── storage.go
├── go.mod
├── go.sum
```

---

## API Endpoints

### Register

```
POST /register
```
Request

```json
{
  "username": "john",
  "password": "password123"
}
```
Response

```json
{
  "message": "User registered successfully"
}
```
---

### Login

```
POST /login
```
Request
```json
{
  "username": "john",
  "password": "password123"
}
```
Response
```json
{
  "token": "<jwt-token>"
}
```

---

### Profile

```
GET /profile
```
Headers
```
Authorization: Bearer <jwt-token>
```
Response

```json
{
  "id": 1,
  "username": "john"
}
```

---

## Authentication Flow

```
Register
    │
    ▼
Hash Password
    │
    ▼
Store User
    │
    ▼
Login
    │
    ▼
Compare Password
    │
    ▼
Generate JWT
    │
    ▼
Return Token
    │
    ▼
Protected Route
    │
Authorization Header
    │
    ▼
JWT Middleware
    │
Verify Token
    │
Extract Claims
    │
    ▼
Profile Handler
```

---

## Concepts Learned

- HTTP Request / Response Lifecycle
- REST APIs
- JSON Encoding / Decoding
- Password Hashing
- bcrypt
- JWT Authentication
- JWT Claims
- Authorization Headers
- Middleware
- Context
- Protected Routes
- Project Organization

---

## Purpose

This project was built as a backend learning project to understand how authentication works internally before using frameworks such as Gin or Fiber.

Production features such as PostgreSQL, Refresh Tokens, Docker, OAuth, Sessions, and Rate Limiting were intentionally excluded to keep the learning focused.

---
Auhtor -
bhavya 