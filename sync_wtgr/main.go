package main

import (
	"fmt"
	"sync"
)

func workers(i int, wg *sync.WaitGroup) {
	defer wg.Done() //signal that the go routin is done.
	fmt.Printf("Worker %d started\n", i)
	// time.Sleep(3000 * time.Millisecond)
	//Some task is happening
	go fmt.Printf("After 3Sec. Worker %d end\n", i)
}
func main() {
	var wg sync.WaitGroup // to store which group is complite it is a type of checklist
	for i := 0; i <= 3; i++ {
		wg.Add(1) //incremant the waight group counter
		go workers(i, &wg)
	}
	wg.Wait()
	fmt.Println("Workers task Complited")
	// time.Sleep(2000 * time.Millisecond)
}
 