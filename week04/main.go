package main

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"catalogserver/batch"
	"catalogserver/catalog"
)

type server struct {
	books *catalog.Catalog
	batch []batch.Book
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{
		"error": message,
	})
}

func (s *server) health(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain")
	w.Write([]byte("ok"))
}

func (s *server) listBooks(w http.ResponseWriter, r *http.Request) {
	books := s.books.List()

	if q := r.URL.Query().Get("year"); q != "" {
		year, err := strconv.Atoi(q)

		if err != nil || year < 1450 || year > 2100 {
			writeError(w, 400, "invalid year")
			return
		}

		filtered := make([]catalog.Book, 0)

		for _, b := range books {
			if b.Year == year {
				filtered = append(filtered, b)
			}
		}

		books = filtered
	}

	writeJSON(w, 200, books)
}

func (s *server) getBook(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))

	if err != nil || id < 1 {
		writeError(w, 400, "id must be a positive integer")
		return
	}

	b, err := s.books.FindByID(id)

	if err != nil {
		writeError(w, 404, "book not found")
		return
	}

	writeJSON(w, 200, b)
}

func (s *server) createBook(w http.ResponseWriter, r *http.Request) {
	var b catalog.Book

	err := json.NewDecoder(r.Body).Decode(&b)

	if err != nil || b.ID < 1 || strings.TrimSpace(b.Title) == "" {
		writeError(w, 400, "send JSON with a positive id and a title")
		return
	}

	if b.Year < 1450 || b.Year > 2100 {
		writeError(w, 400, "year must be between 1450 and 2100")
		return
	}

	err = s.books.Add(b)

	if errors.Is(err, catalog.ErrDuplicateID) {
		writeError(w, 409, "a book with this id already exists")
		return
	}

	writeJSON(w, 201, b)
}

func (s *server) countBooks(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, 200, map[string]int{
		"count": len(s.books.List()),
	})
}

func (s *server) deleteBook(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))

	if err != nil || id < 1 {
		writeError(w, 400, "invalid id")
		return
	}

	err = s.books.Remove(id)

	if err != nil {
		writeError(w, 404, "book not found")
		return
	}

	w.WriteHeader(204)
}

func (s *server) updateBook(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))

	if err != nil || id < 1 {
		writeError(w, 400, "invalid id")
		return
	}

	var b catalog.Book

	err = json.NewDecoder(r.Body).Decode(&b)

	if err != nil || strings.TrimSpace(b.Title) == "" ||
		b.Year < 1450 || b.Year > 2100 {
		writeError(w, 400, "invalid title or year")
		return
	}

	updated, err := s.books.Update(id, b.Title, b.Year)

	if err != nil {
		writeError(w, 404, "book not found")
		return
	}

	writeJSON(w, 200, updated)
}

func (s *server) summary(w http.ResponseWriter, r *http.Request) {
	after := 2000

	if q := r.URL.Query().Get("after"); q != "" {
		n, err := strconv.Atoi(q)

		if err != nil {
			writeError(w, 400, "after must be a year")
			return
		}

		after = n
	}

	ctx, cancel := context.WithTimeout(
		r.Context(), 50*time.Millisecond,
	)

	defer cancel()

	count, err := batch.CountChannels(ctx, s.batch, after, 4)

	if errors.Is(err, context.DeadlineExceeded) {
		writeError(w, 504, "request timeout")
		return
	}

	if err != nil {
		writeError(w, 503, "request cancelled")
		return
	}

	writeJSON(w, 200, map[string]int{
		"after": after,
		"count": count,
		"total": len(s.batch),
	})
}

func logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		next.ServeHTTP(w, r)

		log.Println(r.Method, r.URL.Path, time.Since(start))
	})
}

func newMux(s *server) *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", s.health)
	mux.HandleFunc("GET /books", s.listBooks)
	mux.HandleFunc("GET /books/count", s.countBooks)
	mux.HandleFunc("GET /books/summary", s.summary)
	mux.HandleFunc("GET /books/{id}", s.getBook)
	mux.HandleFunc("POST /books", s.createBook)
	mux.HandleFunc("DELETE /books/{id}", s.deleteBook)
	mux.HandleFunc("PUT /books/{id}", s.updateBook)

	return mux
}

func main() {
	s := &server{
		books: catalog.New(),
		batch: batch.Generate(1000),
	}

	s.books.Add(catalog.Book{
		ID:     1,
		Title:  "The Go Programming Language",
		Author: "Donovan & Kernighan",
		Year:   2015,
	})

	s.books.Add(catalog.Book{
		ID:     2,
		Title:  "Let's Go",
		Author: "Alex Edwards",
		Year:   2022,
	})

	log.Println("Server started: http://localhost:8081")

	log.Fatal(http.ListenAndServe(
		"127.0.0.1:8081", logRequests(newMux(s)),
	))
}
