package main

import "fmt"

func main() {
	// name <- > grade
	studentGrades := make(map[string]int)

	studentGrades["Prince"] = 100
	studentGrades["Alice"] = 90
	studentGrades["Bob"] = 85
	studentGrades["Charlie"] = 95

	fmt.Println("Marks of Bob : ", studentGrades["Bob"])
	studentGrades["Bob"] = 100 /// to assign new vale
	fmt.Println("new Marks of Bob : ", studentGrades["Bob"])

	//delete
	delete(studentGrades, "Bob")
	fmt.Println("Marks of Bob : ", studentGrades["Bob"])
	//check if a key is exists
	grades, exists := studentGrades["David"]
	fmt.Println("Grade is :", grades)
	fmt.Println("David is Exist :", exists)

	//check if a key is exists
	Grades, Exists := studentGrades["Prince"]
	fmt.Println("Grade is :", Grades)
	fmt.Println("Prince is Exist :", Exists)

	//range
	for index, value := range studentGrades {
		fmt.Printf("Key is %s and marks is %d\n", index, value)
	}
	// createing map using a literal
	studentRollNumber := map[string]int{
		"Mohan":  90,
		"Vikash": 95,
		"Ajay":   85,
	}
	for index, value := range studentRollNumber {
		fmt.Printf("---Key is %s and marks is %d\n", index, value)
	}

}
