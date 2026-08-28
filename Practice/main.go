package main

import "fmt"

type Person struct {
	Name    string
	Id      int
	address Address
}
type Address struct {
	Home  string
	Phone int
}
type Employee struct {
	Name   string
	Age    int
	Salary int
	From   string
	Phone  int
}

func main() {
	var person1 = Person{
		Name: "Vikash",
		Id:   2,
		address: Address{
			Home:  "Madhubani",
			Phone: 7645023430,
		},
	}

	person2 := Person{"Ajay", 32, Address{"Basbariya", 9542789909}}
	fmt.Println(person1) //{Vikash 2 {Madhubani 7645023430}}
	fmt.Println(person2) //{Ajay 32 {Basbariya 9542789909}}

	emp1 := Employee{"Mohan", 32, 20000, "Delhi", 7654367032}
	fmt.Println(emp1) //{Mohan Delhi 32 7654367032}
	fmt.Printf("Name is: %s\nAge is: %d\nFrom %s\nPhone number is: %d", emp1.Name, emp1.Age, emp1.From, emp1.Phone)
	//Name is: Mohan
	// From: Delhi
	// Age is: 32
	// Phone number is: 7654367032
	// type Friends struct {
	// 	Name  string
	// 	Still bool
	// }

}
