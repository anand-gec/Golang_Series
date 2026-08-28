package main

import (
	"fmt"
	"time"
)

func sayHello() {
	fmt.Println("Hello RaOne")
	time.Sleep(3000 * time.Millisecond) // to weight 3 sec.
	fmt.Println("Hasse kya mje me ....")
}
func sayHey() {
	fmt.Println("Hey Sweety")
}

func main() {
	fmt.Println("Learning Go Rutins")
	go sayHello()
	sayHey()

	time.Sleep(5000 * time.Millisecond)
}
