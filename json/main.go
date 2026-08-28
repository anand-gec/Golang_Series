package main

import (
	"encoding/json"
	"fmt"
)

type Person struct {
	Name  string `json: "name"`
	Phone int    `json: "phone"`
	Age   int    `json: "age"`
	Email string `json: "email"`
}

func main() {
	fmt.Println("Learning json")
	person := Person{Name: "Vikash", Phone: 9876529876, Age: 23, Email: "ijhbcf@gmail.com"}
	// fmt.Println("Person data is :", person)

	//Convert into JSON Encoding(Marshalling)
	jsonData,err := json.Marshal(person)
	if err != nil {
		fmt.Println("Error is getting to handle marshal", err)
		return
	}
	fmt.Println("Json data is :", string(jsonData))

	//Decoding Unmarshal
	var personData Person
	err = json.Unmarshal(jsonData, &personData)
	if err != nil {
		fmt.Println("Error is getting to handle unmarshal", err)
		return
	}
	fmt.Println("To unmarhsled data",personData)
}
