Reasoning and Approach

I built this project as a simple REST API using Go and PostgreSQL.

The application is structured in layers:
- Handler layer to handle HTTP requests and responses
- Service layer to handle business logic
- Repository layer to interact with the database

This separation makes the code easy to understand, test, and maintain.

I used the Fiber framework because it is fast, lightweight, and simple to use with Go.

User age is not stored in the database. Instead, it is calculated dynamically from the date of birth. This avoids data inconsistency and follows best practices.

All APIs were tested using Postman to ensure correct behavior.

This project helped me understand Go backend development, request handling, database interaction, and clean code structure.
