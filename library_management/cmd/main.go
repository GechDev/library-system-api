package main

import (
    "bufio"
    "fmt"
    "os"
    "strconv"
    "library_management/internal/library"
)

func main() {
    lib := library.NewLibrary()
    scanner := bufio.NewScanner(os.Stdin)

    for {
        fmt.Println("\nLibrary Management System")
        fmt.Println("1. Add Book")
        fmt.Println("2. Remove Book")
        fmt.Println("3. Add Member")
        fmt.Println("4. Borrow Book")
        fmt.Println("5. Return Book")
        fmt.Println("6. List Available Books")
        fmt.Println("7. List Borrowed Books by Member")
        fmt.Println("0. Exit")
        fmt.Print("Choose an option: ")

        scanner.Scan()
        choice := scanner.Text()

        switch choice {
        case "1":
            fmt.Print("Enter Book ID: ")
            scanner.Scan()
            id, _ := strconv.Atoi(scanner.Text())
            fmt.Print("Enter Title: ")
            scanner.Scan()
            title := scanner.Text()
            fmt.Print("Enter Author: ")
            scanner.Scan()
            author := scanner.Text()
            err := lib.AddBook(library.Book{ID: id, Title: title, Author: author})
            if err != nil {
                fmt.Println("Error:", err)
            } else {
                fmt.Println("Book added.")
            }
        case "2":
            fmt.Print("Enter Book ID to remove: ")
            scanner.Scan()
            id, _ := strconv.Atoi(scanner.Text())
            err := lib.RemoveBook(id)
            if err != nil {
                fmt.Println("Error:", err)
            } else {
                fmt.Println("Book removed.")
            }
        case "3":
            fmt.Print("Enter Member ID: ")
            scanner.Scan()
            id, _ := strconv.Atoi(scanner.Text())
            fmt.Print("Enter Member Name: ")
            scanner.Scan()
            name := scanner.Text()
            err := lib.AddMember(library.Member{ID: id, Name: name})
            if err != nil {
                fmt.Println("Error:", err)
            } else {
                fmt.Println("Member added.")
            }
        case "4":
            fmt.Print("Enter Book ID to borrow: ")
            scanner.Scan()
            bookID, _ := strconv.Atoi(scanner.Text())
            fmt.Print("Enter Member ID: ")
            scanner.Scan()
            memberID, _ := strconv.Atoi(scanner.Text())
            err := lib.BorrowBook(bookID, memberID)
            if err != nil {
                fmt.Println("Error:", err)
            } else {
                fmt.Println("Book borrowed.")
            }
        case "5":
            fmt.Print("Enter Book ID to return: ")
            scanner.Scan()
            bookID, _ := strconv.Atoi(scanner.Text())
            fmt.Print("Enter Member ID: ")
            scanner.Scan()
            memberID, _ := strconv.Atoi(scanner.Text())
            err := lib.ReturnBook(bookID, memberID)
            if err != nil {
                fmt.Println("Error:", err)
            } else {
                fmt.Println("Book returned.")
            }
        case "6":
            books := lib.ListAvailableBooks()
            fmt.Println("Available Books:")
            for _, b := range books {
                fmt.Printf("ID: %d, Title: %s, Author: %s\n", b.ID, b.Title, b.Author)
            }
        case "7":
            fmt.Print("Enter Member ID: ")
            scanner.Scan()
            memberID, _ := strconv.Atoi(scanner.Text())
            books := lib.ListBorrowedBooks(memberID)
            fmt.Printf("Borrowed Books by Member %d:\n", memberID)
            for _, b := range books {
                fmt.Printf("ID: %d, Title: %s, Author: %s\n", b.ID, b.Title, b.Author)
            }
        case "0":
            fmt.Println("Exiting...")
            return
        default:
            fmt.Println("Invalid option.")
        }
    }
}
