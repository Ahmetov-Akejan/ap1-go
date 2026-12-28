package batch

import (
	"context"
	"fmt"
	"sync"
)

type Book struct {
	ID    int
	Title string
	Year  int
}

func Generate(n int) []Book {
	books := make([]Book, n)

	for i := range books {
		books[i] = Book{
			ID:    i + 1,
			Title: fmt.Sprintf("Book %d", i+1),
			Year:  1950 + i%76,
		}
	}

	return books
}

func CountChannels(ctx context.Context, books []Book, after, workers int) (int, error) {
	if workers <= 0 {
		return 0, fmt.Errorf("invalid worker count")
	}

	jobs := make(chan Book)
	results := make(chan int)

	var wg sync.WaitGroup

	for i := 0; i < workers; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()

			for b := range jobs {
				if b.Year > after {
					select {
					case results <- 1:
					case <-ctx.Done():
						return
					}
				}
			}
		}()
	}

	go func() {
		defer close(jobs)

		for _, b := range books {
			select {
			case jobs <- b:
			case <-ctx.Done():
				return
			}
		}
	}()

	go func() {
		wg.Wait()
		close(results)
	}()

	total := 0

	for n := range results {
		total += n
	}

	return total, ctx.Err()
}
