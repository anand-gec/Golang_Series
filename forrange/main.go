package main

import "fmt"

func main() {
	for i := 0; i < 1; i++ {    // before i < 4 
		fmt.Println("Number is :", i)
	}
	counter := 0
	for {
		counter++
		if counter == 3 {
			break
		}
	}

	numbers := []int{2,6,9,4}
	for index, value := range numbers {
		fmt.Printf("Index of Numbers is %d, and value of Numbers is %d\n", index,value)
	}

}
