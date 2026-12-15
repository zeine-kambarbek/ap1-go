package catalog

import (
	"errors"
	"fmt"
)

// Book is one record in the catalog.
type Book struct {
	ID     int
	Title  string
	Author string
	Year   int
}

// String makes fmt.Println print a book nicely.
func (b Book) String() string {
	return fmt.Sprintf("#%d %s — %s (%d)", b.ID, b.Title, b.Author, b.Year)
}

// Errors the caller can check with errors.Is.
var (
	ErrDuplicateID = errors.New("duplicate book ID")
	ErrNotFound    = errors.New("book not found")
)

// Catalog stores books in a slice and an index map.
type Catalog struct {
	books []Book
	byID  map[int]int
}

// New returns an empty catalog.
func New() *Catalog {
	return &Catalog{
		byID: make(map[int]int),
	}
}

// Add puts a book at the end.
func (c *Catalog) Add(b Book) error {
	if _, ok := c.byID[b.ID]; ok {
		return fmt.Errorf("add %d: %w", b.ID, ErrDuplicateID)
	}

	c.books = append(c.books, b)
	c.byID[b.ID] = len(c.books) - 1

	return nil
}

// FindByID returns a book by its ID.
func (c *Catalog) FindByID(id int) (Book, error) {
	i, ok := c.byID[id]

	if !ok {
		return Book{}, fmt.Errorf("find %d: %w", id, ErrNotFound)
	}

	return c.books[i], nil
}

// Len returns the number of books.
func (c *Catalog) Len() int {
	return len(c.books)
}

func (c *Catalog) All() []Book {
	out := make([]Book, len(c.books))
	copy(out, c.books)

	return out
}

type Finder interface {
	FindByID(id int) (Book, error)
}

var _ Finder = (*Catalog)(nil)
