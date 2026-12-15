package main

import (
	"fmt"
)

type Member struct {
	ID          int
	Name, Email string
}

type Book struct {
	ID, Year int
	Title    string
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

	fmt.Println("%+v\n", m1)
	fmt.Println("%+v\n", m2)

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
			fmt.Println("%s: no such student\n", name)
		case score == 0:
			fmt.Println("%s: score 0\n", name)
		default:
			fmt.Println("%s: score %d\n", name, score)
		}
	}

	//B4

	books := []Book{
		{ID: 1, Year: 2020, Title: "Book One"},
		{ID: 2, Year: 2021, Title: "Book Two"},
		{ID: 3, Year: 2021, Title: "Book Three"},
		{ID: 4, Year: 2020, Title: "Book Four"},
		{ID: 5, Year: 2021, Title: "Book Five"},
	}

	byYear := make(map[int]int)
	for _, book := range books {
		byYear[book.Year]++
	}

	fmt.Println("Books from 2020: ", byYear[2020])
	fmt.Println("Books from 2021: ", byYear[2021])
}
