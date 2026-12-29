package main

import "fmt"

func main() {
	// Example 1: Basic switch statement
	day := 3

	switch day {
	case 1:
		fmt.Println("Monday")
	case 2:
		fmt.Println("Tuesday")
	case 3:
		fmt.Println("Wednesday")
	case 4:
		fmt.Println("Thrusday")
	case 5:
		fmt.Prinltln("Friday")
	case 6:
		fmt.Println("Saturday")
	default:
		fmt.Println("Sunday")
	}
}
