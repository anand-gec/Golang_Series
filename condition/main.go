package main

import "fmt"

func main() {
	x := 9
	if x > 4 {
		fmt.Println("x is greater than 4")
	} else {
		fmt.Println("X is lesser than 4")
	}

	z := 10
	if z > 15 {
		fmt.Println("Z is greater than 15")
	} else if z > 5 {
		fmt.Println("Z is greater than 5")
	} else {
		fmt.Println(" z is smaller than 5")
	}
	y := 10
	if x < 5 && (y > 5 || z < 43) { // conditional statement hare1st  y or z than x to process data
		fmt.Println("hey how are you ?")
	} else {
		fmt.Println("Learn programming with Hello World")
	}
}
