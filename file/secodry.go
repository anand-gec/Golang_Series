package main

import (
	"fmt"
	"io/ioutil"
)

func main() {
	data := "Hello, Go!"
	fileName := "output.txt"
	err := ioutil.WriteFile(fileName, []byte(data), 0644)
	if err != nil {
		fmt.Println("Error writing file:", err)
		return
	}
	content, err := ioutil.ReadFile(fileName)
	if err != nil {
		fmt.Println("Error reading file:", err)
		return
	}
	fmt.Println("File contents:", string(content))
}
