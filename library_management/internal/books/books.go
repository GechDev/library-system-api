package books

type Book struct {
	ID     int
	Title  string
	Author string
	Status string
}

// Method to change the status of the book
func (b *Book) ChangeStatus(newStatus string) {
	b.Status = newStatus
}