package main

import "fmt"

func main() {
	done := make(chan bool)
	go task(done)

	<-done // block
}
func task(done chan bool) {
	defer func() { done <- true }()

	fmt.Println("processing ... ")

}
