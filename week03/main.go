package main

import (
	"context"
	"fmt"

	"batchapp/batch"
)

func main() {
	books := batch.Generate(1000)

	seq := batch.CountSequential(books, 2000)

	ch, err := batch.CountChannels(
		context.Background(), books, 2000, 4,
	)

	mu := batch.CountMutex(books, 2000, 4)

	fmt.Println("sequential:", seq)
	fmt.Println("channels:", ch, err)
	fmt.Println("mutex:", mu)
	fmt.Println("all equal:", seq == ch && ch == mu)
}
