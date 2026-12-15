package library

import "fmt"

type Book struct {
	ID         string
	Title      string
	Author     string
	IsBorrowed bool
}

type Library struct {
	Books map[string]Book
}

func NewLibrary() *Library {
	return &Library{Books: make(map[string]Book)}
}

func (l *Library) AddBook(book Book) error {
	if _, exists := l.Books[book.ID]; exists {
		return fmt.Errorf("book with ID %s already exists", book.ID)
	}

	l.Books[book.ID] = book
	return nil
}

func (l *Library) BorrowBook(id string) error {
	book, exists := l.Books[id]
	if !exists {
		return fmt.Errorf("book %s not found", id)
	}
	if book.IsBorrowed {
		return fmt.Errorf("book %s is already borrowed", id)
	}

	book.IsBorrowed = true
	l.Books[id] = book
	return nil
}

func (l *Library) ReturnBook(id string) error {
	book, exists := l.Books[id]
	if !exists {
		return fmt.Errorf("book %s not found", id)
	}
	if !book.IsBorrowed {
		return fmt.Errorf("book %s is not borrowed", id)
	}

	book.IsBorrowed = false
	l.Books[id] = book
	return nil
}

func (l *Library) ListAvailableBooks() []Book {
	available := make([]Book, 0)
	for _, book := range l.Books {
		if !book.IsBorrowed {
			available = append(available, book)
		}
	}
	return available
}
