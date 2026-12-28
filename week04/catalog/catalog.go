package catalog

import (
	"errors"
	"sort"
	"sync"
)

var ErrNotFound = errors.New("book not found")
var ErrDuplicateID = errors.New("duplicate id")

type Book struct {
	ID     int    `json:"id"`
	Title  string `json:"title"`
	Author string `json:"author"`
	Year   int    `json:"year"`
}

type Catalog struct {
	mu    sync.RWMutex
	books map[int]Book
}

func New() *Catalog {
	return &Catalog{
		books: make(map[int]Book),
	}
}

func (c *Catalog) Add(b Book) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if _, exists := c.books[b.ID]; exists {
		return ErrDuplicateID
	}

	c.books[b.ID] = b
	return nil
}

func (c *Catalog) FindByID(id int) (Book, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	b, exists := c.books[id]

	if !exists {
		return Book{}, ErrNotFound
	}

	return b, nil
}

func (c *Catalog) List() []Book {
	c.mu.RLock()
	defer c.mu.RUnlock()

	books := make([]Book, 0)

	for _, b := range c.books {
		books = append(books, b)
	}

	sort.Slice(books, func(i, j int) bool {
		return books[i].ID < books[j].ID
	})

	return books
}

func (c *Catalog) Remove(id int) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if _, exists := c.books[id]; !exists {
		return ErrNotFound
	}

	delete(c.books, id)
	return nil
}

func (c *Catalog) Update(id int, title string, year int) (Book, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	b, exists := c.books[id]

	if !exists {
		return Book{}, ErrNotFound
	}

	b.Title = title
	b.Year = year

	c.books[id] = b

	return b, nil
}
