package main

import (
	"batchapp/batch"
	"fmt"
)

func main() {
	books := batch.Generate(1000)

	result := batch.CountSequential(books, 2000)

	fmt.Println("sequential:", result)
}
