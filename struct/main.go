package main

import "fmt"

type Person struct {
	FirstName string
	LastName  string
	Age       int
}

type Contact struct {
	Email string
	Phone int
}

type Address struct {
	House int
	Area  string
	State string
}

type Employ struct {
	Person_Detail  Person
	Person_Contact Contact
	Person_Address Address
}

func main() {
	var vikash Person

	fmt.Println("vikash Person have data :", vikash)

	vikash.FirstName = "Vikash"
	vikash.LastName = "Kushwaha"
	vikash.Age = 22

	fmt.Println("vikash Person have after data :", vikash)

	//2nd method
	// person1 := Person{
	// 	FirstName: "Ajay",
	// 	LastName: "Kumar",
	// 	Age: 23,
	// }
	// fmt.Println("Person 1 is :",person1)

	//new key words
	// var person2 = new(Person)
	// person2.FirstName ="Ranjesh"
	// person2.LastName = "Yadav"
	// person2.Age = 25

	// fmt.Println("Person2 is : ", person2)

	var employ1 Employ
	employ1.Person_Detail = Person{
		FirstName: "Suman",
		LastName:  "Kumar",
		Age:       20,
	}
	employ1.Person_Contact.Email = "sumane25@gmail.com"
	employ1.Person_Contact.Phone = 98765323

	employ1.Person_Address = Address{
		House: 06,
		Area:  "Madhubani",
		State: "Bihar",
	}
// All data print 
	fmt.Println("Employ1 : ", employ1)

	// only one data print 
	fmt.Println("Email is: ", employ1.Person_Contact.Email)
}
