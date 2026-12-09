package library

import (
	"errors"
	"strings"
)

type Book struct {
	ID         string
	Title      string
	Author     string
	IsBorrowed bool
}

type Library struct {
	books map[string]Book
}

func (l *Library) AddBook(book Book) error {
	if strings.TrimSpace(book.ID) == "" || strings.TrimSpace(book.Title) == "" || strings.TrimSpace(book.Author) == "" {
		return errors.New("ID, title and author are required")
	}
	if l.books == nil {
		l.books = make(map[string]Book)
	}
	if _, exists := l.books[book.ID]; exists {
		return errors.New("this book ID already exists")
	}
	l.books[book.ID] = book
	return nil
}

func (l *Library) BorrowBook(id string) error {
	book, exists := l.books[id]
	if !exists {
		return errors.New("book not found")
	}
	if book.IsBorrowed {
		return errors.New("book is already borrowed")
	}
	book.IsBorrowed = true
	l.books[id] = book
	return nil
}

func (l *Library) ReturnBook(id string) error {
	book, exists := l.books[id]
	if !exists {
		return errors.New("book not found")
	}
	if !book.IsBorrowed {
		return errors.New("book has not been borrowed")
	}
	book.IsBorrowed = false
	l.books[id] = book
	return nil
}

func (l *Library) ListAvailableBooks() []Book {
	var available []Book
	for _, book := range l.books {
		if !book.IsBorrowed {
			available = append(available, book)
		}
	}
	return available
}
