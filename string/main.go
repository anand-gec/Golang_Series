package main

import (
	"fmt"
	"strings"
)

func main() {
	data := "apple,mango,banana,guava"
	parts := strings.Split(data, ",") // this functions to separate to basis of ,
	fmt.Println("data in separate form :", parts)

	str := "one two many two or bhi two "
	count := strings.Count(str, "two") // count function can be written in how many time.
	fmt.Println("Counting of two in how much time written :", count)

	// trim functions
	str = "                      Hello Mains        "
	trimmed := strings.TrimSpace(str)
	fmt.Println("Trimmed :", trimmed)


	// to attached the line in functions using saperator
	str1 := "Vikash"
	str2 := "Kushwaha"
	result := strings.Join([]string{str1, "Kumar", str2}, " ")
	fmt.Println("After adding : ", result)

}
