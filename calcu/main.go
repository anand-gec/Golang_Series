package main

import (
	"fmt"
	function "golang/function"
)

func main() {
	fmt.Println("Enter First Number")
	var val1 int
	fmt.Scan(&val1)
	fmt.Println("Enter Second Number")
	var val2 int
	fmt.Scan(&val2)

	fmt.Println("Addition is")
	function.Add(val1, val2)
	fmt.Println("Subtraction is")
	function.Sub(val1, val2)
	fmt.Println("Multiplication is")
	function.Multi(val1, val2)
	fmt.Println("Division is")
	function.Div(float64(val1), float64(val2))

}
