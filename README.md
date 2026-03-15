# Go Bookstore REST API

A simple **RESTful CRUD API** for managing books, built using **Golang, GORM, and MySQL**.
This project demonstrates how to build a basic backend service with a clean project structure and database integration.

## Features

* Create a new book
* Retrieve all books
* Retrieve a single book by ID
* Update book information
* Delete a book
* MySQL database integration using GORM ORM
* Clean modular project structure

## Tech Stack

* **Language:** Go (Golang)
* **Framework:** Gorilla Mux
* **ORM:** GORM
* **Database:** MySQL

## Project Structure

```
go-bookstore
│
├── main.go
├── go.mod
│
├── pkg
│   ├── config       # Database configuration
│   ├── controllers  # API request handlers
│   ├── models       # Database models
│   └── routes       # API routes
```

## Installation

1. Clone the repository

```
git clone https://github.com/yourusername/go-bookstore.git
```

2. Navigate to the project directory

```
cd go-bookstore
```

3. Install dependencies

```
go mod tidy
```

4. Configure MySQL database connection in:

```
pkg/config/app.go
```

5. Run the application

```
go run main.go
```

The server will start on:

```
http://localhost:9010
```

## API Endpoints

| Method | Endpoint   | Description       |
|--------|------------|-------------------|
| GET    | /book      | Get all books     |
| GET    | /book/{id} | Get book by ID    |
| POST   | /book      | Create a new book |
| PUT    | /book/{id} | Update a book     |
| DELETE | /book/{id} | Delete a book     |

## Example Book JSON

```
{
  "name": "The Go Programming Language",
  "author": "Alan Donovan",
  "publication": "Addison-Wesley"
}
```

## Purpose

This project was created as a **learning exercise to understand REST API development in Go**, including routing, database integration, and structuring a backend application.

## License

This project is open-source and available under the MIT License.
