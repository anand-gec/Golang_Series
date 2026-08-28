package function

import "fmt"

// Function and call
func Hello() {
	fmt.Println("Good Night...... ")
}

// func Add(a, b int) int {
// 	return a + b

func Add(a, b int) (addition int) {
	addition = a + b
	fmt.Println(addition)
	return
}
func Sub(a, b int) (subtraction int) {
	subtraction = a - b
	fmt.Println(subtraction)
	return
}

func Multi(a, b int) (result int) {
	result = a * b
	fmt.Println(result)
	return
}
func Div(a, b float64) (division float64) {
	division = a / b
	fmt.Println(division)
	return
}
func main() {
	Hello()
	ans := Add(3, 7)
	fmt.Println("Addition is :", ans)
	results := Multi(5, 7) //hare result is not to be hare any work
	fmt.Println("Multiple is :", results)

}
