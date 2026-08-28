package main

import (
	"fmt"
	"io"
	"os"
)

func main() {
	// Write code to write data to a file and read it back
	// to create one file
	file, err := os.Create("textfile.txt")
	if err != nil {
		fmt.Println("Error when creating file", err)
	}
	defer file.Close()
	//write something in file.
	content := "Hello, Go!"
	_, error := io.WriteString(file, content+"\n")
	if error != nil {
		fmt.Println("Error when to write in file ", error)
		return
	}
	//to open the file
	file, errors := os.Open("textfile.txt")
	if errors != nil {
		fmt.Println("Errors detected when file is opening time ", errors)
		return
	}
	//to read the file
	buffer := make([]byte, 1024)
	for {
		n, errs := file.Read(buffer)
		if errs == io.EOF {
			break
		}
		if errs != nil {
			fmt.Println("Errors occur when read file ", errs)
			return
		}
		fmt.Println(string(buffer[:n]))
	}

	/*  //short to write code
		// Read the entire file into a byte slice
	content, err := os.ReadFile("textfile. txt")
	if err != nil {
	fmt.Println("Error while reading file ", err)
	return

	fmt.Println(string(content))
	*/

}
