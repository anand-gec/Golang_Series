package main

import (
	"fmt"
	"net/url"
)

func main() {
	fmt.Println("Learning new url ")
	rawURL := "postgresql://postgres:xdthjmkutrwxs@db.rknodqxmzgvfkckvtiph.supabase.co:5432/postgres"

	parsedURL, err := url.Parse(rawURL)
	if err != nil {
		fmt.Println("Error is getting to parse url", err)
		return
	}

	fmt.Println("Schema is  :", parsedURL.Scheme)
	fmt.Println("Host is : ", parsedURL.Host)
	fmt.Println("Path is : ", parsedURL.Path)
	fmt.Println("Port is : ", parsedURL.Port()) // hare parsedURL.Port"()" due to port is pointer type data store

	//modify URL component
	parsedURL.Path = "/newpath"

	//Constructing a new url to a new string
	newurl := parsedURL.String()
	fmt.Println("After change path", newurl)

}
