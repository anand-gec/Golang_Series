package main

import (
	"fmt"
	"sync"
	"time"
)
// Concurrency.....
/*
func Worker(url string) string {
	time.Sleep(time.Millisecond * 30)
	fmt.Printf("image Process %s\n", url)
	return url
}

func main() {
	startTime := time.Now()

	result1 := Worker("image_1.png")
	result2 := Worker("image_2.png")
	result3 := Worker("image_3.png")
	fmt.Println("result1", result1)
	fmt.Println("result2", result2)
	fmt.Println("result3", result3)

	fmt.Printf("It took %s ms.\n", time.Since(startTime))

}
*/

//Go Routines.....

func Worker(url string, wg *sync.WaitGroup) {
	defer wg.Done()
	time.Sleep(time.Millisecond * 30)
	fmt.Printf("image Process %s\n", url)
}

func main() {
	var wg sync.WaitGroup
	startTime := time.Now()

	wg.Add(5)
	go Worker("image_1.png", &wg)
	go Worker("image_2.png", &wg)
	go Worker("image_3.png", &wg)
	go Worker("image_4.png", &wg)
	go Worker("image_5.png", &wg)

	wg.Wait()

	fmt.Printf("It took %s ms.\n", time.Since(startTime))

}

// Channels... 
/*
func Worker(url string, wg *sync.WaitGroup, resultChan chan string) {
	defer wg.Done()
	time.Sleep(time.Millisecond * 30)
	fmt.Printf("image Process %s\n", url)
	resultChan <- url
}

func main() {
	var wg sync.WaitGroup
	resultChan := make(chan string, 5)
	startTime := time.Now()

	wg.Add(5)
	go Worker("image_1.png", &wg, resultChan)
	go Worker("image_2.png", &wg, resultChan)
	go Worker("image_3.png", &wg, resultChan)
	go Worker("image_4.png", &wg, resultChan)
	go Worker("image_5.png", &wg, resultChan)

	wg.Wait()
	close(resultChan)

	for result := range resultChan {
		fmt.Printf("received: %s\n", result)
	}

	fmt.Printf("It took %s ms.\n", time.Since(startTime))

} 
 */
