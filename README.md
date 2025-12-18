
This project is a backend application written in Go. ---> (Check What are the features are implemented in this backend project )

# Go User API

A simple Go backend API built using:
- Go (Golang)
- PostgreSQL
- Fiber
- sqlc

## Features
- Create User
- Get User by ID (with age calculation)
- List Users
- Update User
- Delete User

## How to Run
1. Set PostgreSQL credentials
2. Run migrations
3. Start server:
   go run cmd/server/main.go

## API Endpoints
POST   /users  
GET    /users  
GET    /users/:id  
PUT    /users/:id  
DELETE /users/:id
