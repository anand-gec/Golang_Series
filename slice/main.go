package main

import (
	"fmt"
	"slices"
)

func main() {

	// numbers := []int{3, 6}
	// numbers = append(numbers, 2)
	// numbers = append(numbers, 9)
	// numbers = append(numbers, 1)

	// fmt.Println("Slice is :", numbers)
	// output is : Slice is : [3 6 2 9 1]

	numbers := make([]int, 3, 6)
	numbers = append(numbers, 2)
	numbers = append(numbers, 9)
	numbers = append(numbers, 1)
	numbers = append(numbers, 21)
	numbers = append(numbers, 91)
	numbers = append(numbers, 5)
	numbers = append(numbers, 4)
	fmt.Println("Slice is :", numbers)
	fmt.Println("Length of Slice is :", len(numbers))
	fmt.Println("Capacity of Slice is :", cap(numbers))

	// output is : Slice is : [0 0 0 2 9 1 21 91 5 4]

	//Delete functions will be form hare
	numbers = slices.Delete(numbers, 0, 3) // delete the index o to til 2 3 is to continue
	fmt.Println("Slice is :", numbers)
	fmt.Println("Length of Slice is :", len(numbers))
	fmt.Println("Capacity of Slice is :", cap(numbers))

	// output is : Slice is : [2 9 21 91 5 4]

}
