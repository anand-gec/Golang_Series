package main

import (
	"fmt"
	"strconv"
)

func main() {
	var number int = 53
	fmt.Println("Number is ", number)
	fmt.Printf("Type of number is %T\n", number)

	var data float64 = float64(number) // convert int to float data of number
	data = data + 1.35
	fmt.Println("Data is :", data)
	fmt.Printf("Type of data is %T\n", data)

	// integer to string conversion
	number = 432
	str := strconv.Itoa(number)
	fmt.Println("Value of number is :", str)
	fmt.Printf("Type of number is %T\n", str)

	number_string := "98765"
	number_int, _ := strconv.Atoi(number_string)
	number_int = number_int + 875
	fmt.Println("number_int is : ", number_int)
	fmt.Printf("number_int type is %T\n", number_int)

	numbers_string := "987.65"
	number_float, _ := strconv.ParseFloat(numbers_string, 64)
	fmt.Println("number_int is : ", number_float)
	fmt.Printf("number_int type is %T\n", number_float)
}
