
package main

import (
	"errors"
	"fmt"

	"catalogapp/catalog"
)

// B1: Struct
type Member struct {
	ID          int
	Name, Email string
}

// I1: исправление ошибки — pointer receiver
type Shelf struct {
	titles []string
}

func (s *Shelf) Add(t string) {
	s.titles = append(s.titles, t)
}

// I2: Group by author
func byAuthor(books []catalog.Book) map[string][]catalog.Book {
	result := make(map[string][]catalog.Book)

	for _, b := range books {
		result[b.Author] = append(result[b.Author], b)
	}
	return result
}

// I4: Finder, который всегда возвращает ErrNotFound
type emptyFinder struct{}

func (emptyFinder) FindByID(id int) (catalog.Book, error) {
	return catalog.Book{}, catalog.ErrNotFound
}

// Общая функция из задания 7.9
func show(f catalog.Finder, id int) {
	b, err := f.FindByID(id)

	if errors.Is(err, catalog.ErrNotFound) {
		fmt.Println("not found:", id)
		return
	}
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	fmt.Println("found:", b)
}

func main() {
	fmt.Println("===== B1: STRUCT =====")

	m1 := Member{ID: 1, Name: "Alex", Email: "alex@mail.com"}

	var m2 Member
	m2.ID = 2
	m2.Name = "John"
	m2.Email = "john@mail.com"

	fmt.Printf("%+v\n", m1)
	fmt.Printf("%+v\n", m2)

	fmt.Println("\n===== B2: LEN AND CAP =====")

	s := make([]int, 0, 3)
	s = append(s, 1, 2)
	t := append(s, 3)
	u := append(t, 4)

	fmt.Println(len(s), cap(s), len(t), cap(t), len(u), cap(u))

	fmt.Println("\n===== B3: MAP =====")

	scores := map[string]int{
		"aigerim": 0,
		"daniyar": 85,
	}

	for _, name := range []string{"aigerim", "daniyar", "timur"} {
		score, ok := scores[name]

		if !ok {
			fmt.Println("no such student:", name)
		} else if score == 0 {
			fmt.Println("score 0 (present):", name)
		} else {
			fmt.Println("score", score, ":", name)
		}
	}

	fmt.Println("\n===== B4: COUNT BY YEAR =====")

	books := []catalog.Book{
		{ID: 1, Title: "Go Basics", Author: "Alex", Year: 2022},
		{ID: 2, Title: "Learning Go", Author: "John", Year: 2023},
		{ID: 3, Title: "Go Advanced", Author: "Alex", Year: 2022},
	}

	counts := make(map[int]int)
	for _, b := range books {
		counts[b.Year]++
	}
	fmt.Println("Books from 2022:", counts[2022])

	fmt.Println("\n===== I1: POINTER RECEIVER =====")

	sh := Shelf{}
	sh.Add("Go")
	fmt.Println("Shelf length:", len(sh.titles))

	fmt.Println("\n===== I2: GROUP BY AUTHOR =====")

	groups := byAuthor(books)
	for _, b := range groups["Alex"] {
		fmt.Println(b.Title)
	}

	fmt.Println("\n===== I3: SLICE SHARING =====")

	nums := []int{1, 2, 3, 4}
	a := nums[:2]
	a = append(a, 99)
	fmt.Println(nums)

	fmt.Println("\n===== I4: EMPTY FINDER =====")

	show(emptyFinder{}, 42)

	fmt.Println("\n===== MAIN CATALOG =====")

	c := catalog.New()

	for _, b := range books {
		if err := c.Add(b); err != nil {
			fmt.Println("error:", err)
		}
	}

	fmt.Println("Catalog length:", c.Len())
	show(c, 2)
	show(c, 42)

	fmt.Println("\n===== A1: RENAME =====")

	err := c.Rename(1, "New Go Basics")
	fmt.Println("Rename error:", err)
	show(c, 1)

	fmt.Println("\n===== A2: SEARCH =====")

	for _, b := range c.Search("go") {
		fmt.Println(b)
	}

	fmt.Println("\n===== A3: REMOVE =====")

	err = c.Remove(2)
	fmt.Println("Remove error:", err)
	fmt.Println("Catalog length:", c.Len())
	show(c, 3)

	fmt.Println("\n===== A4: SLICE CATALOG =====")

	sc := &catalog.SliceCatalog{}
	sc.Add(catalog.Book{
		ID: 10, Title: "Go with Slice",
		Author: "Alex", Year: 2024,
	})
	show(sc, 10)
}
