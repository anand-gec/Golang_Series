package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {           //() parameter  {}   return type 
	// fmt.Println("Know about You ?")
	// var name string
	// fmt.Scan(&name)
	// fmt.Println("What's Your age ?")
	// var age string
	// fmt.Scan(&age)
	// fmt.Println("Type your Email ?")
	// var email string
	// fmt.Scan(&email)

	// fmt.Println("Your name is: ", name, "\nYor age is: ", age, "\nYour Email is:", email)

	fmt.Println("What is your name: ?")
	reader := bufio.NewReader(os.Stdin)
	name, _ := reader.ReadString('\n')
	fmt.Println("Hey: ", name )
}
