package main

import (
	"fmt"
)

func modifyValueRefrance(number *int) {
	*number = *number * 2
}

func main() {
	// var number int
	number := 2

	// var ptr *int
	// ptr = &number

	// 4 lines uper write to short
	ptr := &number
	// fmt.Println("Number have Value is : ", number) //line no. 16
	fmt.Println("Pointer contains", ptr)
	fmt.Println("Number have Value is :", *ptr)

	var pointer *int // default pointer is nil.
	if pointer == nil {
		fmt.Println("Pointer is not assign ")
	}

	value := 10
	modifyValueRefrance(&value)    // through hare change the value of uper modifyValueRefrance functions .
	fmt.Println("Value Contance :", value)

}
