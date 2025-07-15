package users

type Member struct {
	ID           int
	Name         string
	BorrowedBooks []Book
}

func (m *Member) BorrowBook(book Book) {
	m.BorrowedBooks = append(m.BorrowedBooks, book)
}

func (m *Member) ReturnBook(bookID int) {
	for i, book := range m.BorrowedBooks {
		if book.ID == bookID {
			m.BorrowedBooks = append(m.BorrowedBooks[:i], m.BorrowedBooks[i+1:]...)
			break
		}
	}
}