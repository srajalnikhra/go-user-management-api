# Go User Management API

A simple RESTful User Management API built using Go's standard `net/http` package.

This project demonstrates CRUD operations, REST API design, JSON handling, request validation, and proper HTTP status codes without using any third-party frameworks.

---

## Features

- Create User
- Get All Users
- Get User by ID
- Update User
- Delete User
- Required field validation (First Name, Last Name, Email, Phone)
- Unique User ID validation
- Unique Email validation
- Proper HTTP status codes
- JSON request & response handling

---

## Tech Stack

- Go
- net/http
- encoding/json

---

## Project Structure

```
go-user-management-api/
│
├── go.mod
├── main.go
└── README.md
```

---

## Architecture

Client (Postman)

↓

Go HTTP Server

↓

In-Memory User Storage (Slice)

↓

JSON Response

---

## API Endpoints

| Method | Endpoint | Description |
|---------|----------|-------------|
| GET | / | Server Status |
| POST | /users | Create User |
| GET | /users | Get All Users |
| GET | /users/{id} | Get User By ID |
| PUT | /users/{id} | Update User |
| DELETE | /users/{id} | Delete User |

---

## Sample Request

### Create User

POST `/users`

```json
{
  "id": 1,
  "firstName": "Srajal",
  "lastName": "Nikhra",
  "email": "srajal@gmail.com",
  "phone": "9876543210",
  "dob": "2003-02-15"
}
```

---

## Success Response

```json
{
  "id": 1,
  "firstName": "Srajal",
  "lastName": "Nikhra",
  "email": "srajal@gmail.com",
  "phone": "9876543210",
  "dob": "2003-02-15"
}
```

---

## HTTP Status Codes

| Status Code | Meaning |
|-------------|---------|
| 200 OK | Successful GET / PUT |
| 201 Created | User Created |
| 204 No Content | User Deleted |
| 400 Bad Request | Invalid Request |
| 404 Not Found | User Not Found |
| 405 Method Not Allowed | Invalid HTTP Method |

---

## Run Locally

Clone the repository

```bash
git clone https://github.com/srajalnikhra/go-user-management-api.git
```

Move into the project

```bash
cd go-user-management-api
```

Run the server

```bash
go run main.go
```

Server starts at

```
http://localhost:8080
```

---

## Learning Objectives

This project was built to practice:

- REST API Development
- CRUD Operations
- HTTP Routing
- JSON Encoding & Decoding
- URL Parameters
- Request Validation
- Response Handling
- Go Standard Library