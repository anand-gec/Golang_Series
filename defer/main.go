package main

import "fmt"

func add(a, b int) int {
	return a + b
}

func main() {
	// fmt.Println("Hello")
	// defer fmt.Println("My")
	// fmt.Println("Sweety")
	defer fmt.Println("Hello i am 1st writing... but use of defer to exicute last")
	fmt.Println("Starts the Program")
	data := add(3, 7)
	fmt.Println("Data is  :", data)
}
