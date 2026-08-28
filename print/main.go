package main

import "fmt"

func main() {
	name := "vikash"
	age := 15
	salary := 15000.5000
	email := "kumarkushwaha123@gmail.com"
	fmt.Println("name: ", name, "\nage: ", age, "\nsalary: ", salary, "\nemail: ", email)
	fmt.Println("to print same just like new")
	// fmt.Printf("name is %s\n", name)
	// fmt.Printf("age is %d\n", age)
	// fmt.Printf("salary is %2f\n", salary)
	// fmt.Printf("email is %s\n", email)
	// fmt.Printf("name datatype is : %T\n", name)
	fmt.Printf("name is: %s\nage is: %d\nsalary is: %2f\nemail is: %s\n", name, age, salary, email)
}
