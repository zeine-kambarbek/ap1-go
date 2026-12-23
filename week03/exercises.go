package main

import (
	"errors"
	"fmt"
	"sync"
	"time"

	"batchapp/batch"
)

// ==================== BASIC ====================

// B1: Start goroutines without WaitGroup
func helloWithoutWaitGroup() {
	for i := 1; i <= 5; i++ {
		go func(n int) {
			fmt.Println("hello", n)
		}(i)
	}

	fmt.Println("main finished")
}

// B1: Start goroutines with WaitGroup
func helloWithWaitGroup() {
	var wg sync.WaitGroup

	for i := 1; i <= 5; i++ {
		wg.Add(1)

		go func(n int) {
			defer wg.Done()
			fmt.Println("hello", n)
		}(i)
	}

	wg.Wait()
	fmt.Println("all goroutines finished")
}

// B2: Buffered channel
func channelPrediction() {
	ch := make(chan int, 2)

	ch <- 10
	ch <- 20

	close(ch)

	for v := range ch {
		fmt.Print(v, " ")
	}

	v, ok := <-ch
	fmt.Println(v, ok)
}

// B3: Fix deadlock using a buffered channel
func fixDeadlock() {
	ch := make(chan string, 1)

	ch <- "ping"

	fmt.Println(<-ch)
}

// B3: Fix deadlock using a goroutine
func fixDeadlockWithGoroutine() {
	ch := make(chan string)

	go func() {
		ch <- "ping"
	}()

	fmt.Println(<-ch)
}

// B4: Calculate squares concurrently
func squares(nums []int) []int {
	res := make([]int, len(nums))

	var wg sync.WaitGroup

	for i, num := range nums {
		wg.Add(1)

		go func(i, num int) {
			defer wg.Done()
			res[i] = num * num
		}(i, num)
	}

	wg.Wait()

	return res
}

// ==================== INTERMEDIATE ====================

// I1: Predict select
func selectPrediction() {
	jobs := make(chan int, 1)

	for i := 1; i <= 3; i++ {
		select {
		case jobs <- i:
			fmt.Println("queued", i)
		default:
			fmt.Println("full", i)
		}
	}
}

// I2: Return the first value or timeout
func firstOrTimeout(ch <-chan string, d time.Duration) (string, error) {
	timer := time.NewTimer(d)
	defer timer.Stop()

	select {
	case value, ok := <-ch:
		if !ok {
			return "", errors.New("channel closed before receiving a value")
		}
		return value, nil

	case <-timer.C:
		return "", errors.New("timeout")
	}
}

// I3: Unsafe version - shared slice without mutex
func appendTitlesRacy(titles []string) []string {
	var wg sync.WaitGroup

	for _, title := range titles {
		wg.Add(1)

		go func(title string) {
			defer wg.Done()

			titles = append(titles, title)
		}(title)
	}

	wg.Wait()

	return titles
}

// I3: Safe version - shared slice protected by mutex
func appendTitlesSafe(titles []string) []string {
	var wg sync.WaitGroup
	var mu sync.Mutex

	for _, title := range titles {
		wg.Add(1)

		go func(title string) {
			defer wg.Done()

			mu.Lock()
			titles = append(titles, title)
			mu.Unlock()
		}(title)
	}

	wg.Wait()

	return titles
}

// I4: Count books by year after 2000 using a worker pool
func countYearsAfter2000(books []batch.Book, workers int) map[int]int {
	if workers < 1 {
		workers = 1
	}

	jobs := make(chan batch.Book)
	years := make(chan int)

	var wg sync.WaitGroup

	// Workers receive books and send matching years.
	for w := 0; w < workers; w++ {
		wg.Add(1)

		go func() {
			defer wg.Done()

			for book := range jobs {
				if book.Year > 2000 {
					years <- book.Year
				}
			}
		}()
	}

	// Coordinator closes years after all workers finish.
	go func() {
		wg.Wait()
		close(years)
	}()

	// Producer sends books and closes jobs.
	go func() {
		defer close(jobs)

		for _, book := range books {
			jobs <- book
		}
	}()

	// Main goroutine is the only one that writes to the map.
	result := make(map[int]int)

	for year := range years {
		result[year]++
	}

	return result
}
