package main

import (
	"catalogapp/catalog"
	"errors"
	"fmt"
)

type Member struct {
	ID          int
	Name, Email string
}

type Book struct {
	ID, Year      int
	Title, Author string
}

type Shelf struct {
	titles []string
}

func (s *Shelf) Add(t string) {
	s.titles = append(s.titles, t)
}

func byAuthor(books []Book) map[string][]Book {
	result := make(map[string][]Book)

	for _, book := range books {
		result[book.Author] = append(result[book.Author], book)
	}
	return result
}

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

type emptyFinder struct{}

func (emptyFinder) FindByID(id int) (catalog.Book, error) {
	return catalog.Book{}, catalog.ErrNotFound
}

func main() {

	// B1
	m1 := Member{
		ID:    1,
		Name:  "Jane Doe",
		Email: "jane.doe@example.com",
	}

	var m2 Member
	m2.ID = 2
	m2.Name = "John Doe"
	m2.Email = "john.doe@example.com"

	fmt.Printf("%+v\n", m1)
	fmt.Printf("%+v\n", m2)

	//B2

	s := make([]int, 0, 3)
	s = append(s, 1, 2)
	t := append(s, 3)
	u := append(t, 4)
	fmt.Println(len(s), cap(s), len(t), cap(t), len(u), cap(u))

	// B3

	scores := map[string]int{
		"aigerim": 0,
		"danyar":  85,
	}

	names := []string{"aigerim", "danyar", "timur"}
	for _, name := range names {
		score, ok := scores[name]
		switch {
		case !ok:
			fmt.Printf("%s: no such student\n", name)
		case score == 0:
			fmt.Printf("%s: score 0\n", name)
		default:
			fmt.Printf("%s: score %d\n", name, score)
		}
	}

	//B4

	books := []Book{
		{ID: 1, Year: 2020, Title: "Book One", Author: "Jane Doe"},
		{ID: 2, Year: 2021, Title: "Book Two", Author: "John Doe"},
		{ID: 3, Year: 2021, Title: "Book Three", Author: "Jane Doe"},
		{ID: 4, Year: 2020, Title: "Book Four", Author: "John Doe"},
		{ID: 5, Year: 2021, Title: "Book Five", Author: "Jane Doe"},
	}

	byYear := make(map[int]int)
	for _, book := range books {
		byYear[book.Year]++
	}

	fmt.Println("Books from 2020: ", byYear[2020])
	fmt.Println("Books from 2021: ", byYear[2021])

	// I1

	sh := Shelf{}
	sh.Add("Go")
	sh.Add("Python")
	fmt.Println(len(sh.titles))

	// I2

	grouped := byAuthor(books)

	for _, book := range grouped["Jane Doe"] {
		fmt.Println(book.Title)
	}

	// I3

	nums := []int{1, 2, 3, 4}
	a := nums[:2]
	a = append(a, 99)
	fmt.Println(nums)

	// Catalog

	c := catalog.New()

	booksForCatalog := []catalog.Book{
		{ID: 1, Title: "The Go Programming Language", Author: "Donovan & Kernighan", Year: 2015},
		{ID: 2, Title: "Let's Go", Author: "Alex Edwards", Year: 2022},
		{ID: 1, Title: "Duplicate Book", Author: "Someone", Year: 2020},
	}

	for _, b := range booksForCatalog {
		if err := c.Add(b); err != nil {
			fmt.Println("error:", err)
		}
	}
	fmt.Println("books in catalog:", c.Len())
	for i, b := range c.All() {
		fmt.Println(i+1, b)
	}

	show(c, 2)
	show(c, 42)

	// I4
	show(emptyFinder{}, 10)
}
