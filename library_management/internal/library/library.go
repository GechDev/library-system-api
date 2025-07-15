package library

import (
	"errors"
)

type Book struct {
	ID     int
	Title  string
	Author string
	Status string // "available" or "borrowed"
}

type Member struct {
	ID           int
	Name         string
	BorrowedBooks []Book
}

type LibraryManager interface {
	AddBook(book Book) error
	RemoveBook(bookID int) error
	BorrowBook(bookID int, memberID int) error
	ReturnBook(bookID int, memberID int) error
	ListAvailableBooks() []Book
	ListBorrowedBooks(memberID int) []Book
}

type Library struct {
	books   map[int]Book
	members map[int]Member
}

func NewLibrary() *Library {
	return &Library{
		books:   make(map[int]Book),
		members: make(map[int]Member),
	}
}

func (l *Library) AddBook(book Book) error {
	if _, exists := l.books[book.ID]; exists {
		return errors.New("book already exists")
	}
	book.Status = "available"
	l.books[book.ID] = book
	return nil
}

func (l *Library) RemoveBook(bookID int) error {
	if _, exists := l.books[bookID]; !exists {
		return errors.New("book not found")
	}
	delete(l.books, bookID)
	return nil
}
func (l *Library) AddMember(member Member) error {
    if _, exists := l.members[member.ID]; exists {
        return errors.New("member already exists")
    }
    l.members[member.ID] = member
    return nil
}

func (l *Library) BorrowBook(bookID int, memberID int) error {
	book, exists := l.books[bookID]
	if !exists {
		return errors.New("book not found")
	}
	if book.Status == "borrowed" {
		return errors.New("book is already borrowed")
	}

	member, memberExists := l.members[memberID]
	if !memberExists {
		return errors.New("member not found")
	}

	book.Status = "borrowed"
	l.books[bookID] = book
	member.BorrowedBooks = append(member.BorrowedBooks, book)
	l.members[memberID] = member
	return nil
}

func (l *Library) ReturnBook(bookID int, memberID int) error {
	book, exists := l.books[bookID]
	if !exists {
		return errors.New("book not found")
	}
	if book.Status == "available" {
		return errors.New("book is not borrowed")
	}

	member, memberExists := l.members[memberID]
	if !memberExists {
		return errors.New("member not found")
	}

	book.Status = "available"
	l.books[bookID] = book

	for i, b := range member.BorrowedBooks {
		if b.ID == bookID {
			member.BorrowedBooks = append(member.BorrowedBooks[:i], member.BorrowedBooks[i+1:]...)
			break
		}
	}
	l.members[memberID] = member
	return nil
}

func (l *Library) ListAvailableBooks() []Book {
	var availableBooks []Book
	for _, book := range l.books {
		if book.Status == "available" {
			availableBooks = append(availableBooks, book)
		}
	}
	return availableBooks
}

func (l *Library) ListBorrowedBooks(memberID int) []Book {
	member, exists := l.members[memberID]
	if !exists {
		return nil
	}
	return member.BorrowedBooks
}