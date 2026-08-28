package main

import (
	"fmt"
	"io/ioutil"
	"net/http"
)

func main() {
	fmt.Println("Learning web service")
	serverResponse, err := http.Get("https://jsonplaceholder.typicode.com/users")
	if err != nil {
		fmt.Println("Error geting to response server", err)
		return
	}
	defer serverResponse.Body.Close()
	fmt.Println("Type of response is :", serverResponse)
	fmt.Printf("Type of response is : %T\n", serverResponse)

	data, err := ioutil.ReadAll(serverResponse.Body)
	if err != nil {
		fmt.Println("Error geting to read data")
		return
	}
	fmt.Println("Response : ", string(data))

}
