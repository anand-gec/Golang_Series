package main

import (
	"fmt"
	"time"
)

func main() {
	currentTime := time.Now()
	fmt.Println("Current time is : ", currentTime)
	fmt.Printf("Type of current time is %T\n", currentTime)

	// formatted := currentTime.Format("02-01-2006")
	formatted := currentTime.Format("02-01-2006, 15:04 PM, Monday") //it is fixed.. like 02-01.... many to show current time
	fmt.Println("Formated time is :", formatted)

	layout_str := "2006-01-02"
	dataStr := "2023-11-25"
	formatted_time, _ := time.Parse(layout_str, dataStr)
	fmt.Println("Formated Time USA based in :", formatted_time)

	// add 1 more day
	new_date := currentTime.Add(24 * time.Hour)
	fmt.Println("new_date time : ", new_date)
	formatted_new_date := new_date.Format("2006/01/02") // formated date  2006/01/02
	fmt.Println("After formated new date is : ", formatted_new_date)

}

// packages   for Documentation... to read this
// Time & Date Conversion

// . Go provides a powerful time package for handling time and date-related operations.
// . the format "2006-01-02 15:04:05" might seem a bit strange at first, but it's chosen for a specific reason. In Go's time package, the reference date and time for formatting are fixed as "January 2, 2006, 3:04:05 PM", MST (Mountain Standard Time)
// . This time is chosen because it is easy to remember and it is also the time when Go was officially announced.

// Let's break down the format "2006-01-02 15:04:05" step by step:

// . 2006: This represents the year part of the date. The year is written as 2006, not the conventional YYYY format.
// . 01: This represents the month part of the date. The month is written as 01, not in the conventional MM format. January is represented by 01.
// . 02: This represents the day part of the date. The day is written as 02, not the conventional DD format.
// . 15: This represents the hour part of the time in a 24-hour format.
// . 04: This represents the minute part of the time.
// . 05: This represents the second part of the time.
