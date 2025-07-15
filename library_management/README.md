# Library Management System

This is a console-based library management system built in Go. The system allows users to manage books and members effectively.

## Project Structure

```
library_management
├── cmd
│   └── main.go          # Entry point of the application
├── internal
│   ├── books
│   │   └── books.go     # Defines the Book struct and related methods
│   ├── users
│   │   └── users.go     # Defines the Member struct and related methods
│   └── library
│       └── library.go    # Implements the LibraryManager interface
├── go.mod                # Module definition and dependencies
└── README.md             # Project documentation
```

## Setup Instructions

1. Clone the repository to your local machine.
2. Navigate to the project directory.
3. Run `go mod tidy` to install the necessary dependencies.

## Usage

To run the library management system, execute the following command in your terminal:

```
go run cmd/main.go
```

## Functionality

- **Book Management**: Add, remove, borrow, and return books.
- **Member Management**: Add members and track borrowed books.
- **Listing**: View available and borrowed books.

This project is designed to be a simple yet effective library management tool, demonstrating the use of Go for console applications.