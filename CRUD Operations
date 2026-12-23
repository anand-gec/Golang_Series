package main

import (
	"database/sql"
	"fmt"
	"log"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

var dbm *sql.DB

func ConnectDB() {
	db, err := sql.Open("mysql", "root:Anand@23@tcp(127.0.0.1:3306)/student")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("MYSQL Connected...")
	dbm = db
}

func CreateTable() {
	query := `Create table if not exists student (
	sid int auto_increment,
	name text not null,
	course text not null,
	created_at datetime,
	primary key(sid)
	);`
	_, err := dbm.Exec(query)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Successfully Created table")
}

func InsertInfo() {
	name := "Vikash"
	course := "B.A"
	created_at := time.Now()
	result, err := dbm.Exec(`insert into student (name,course,created_at) values(?,?,?)`, name, course, created_at)
	if err != nil {
		log.Fatal(err)
	} else {
		value, _ := result.LastInsertId()
		fmt.Println("Record insert for Student ID", value)
	}
}

func UpdateInfo() {
	sid := 10
	name := "Ajay"
	_, err := dbm.Exec(`update student set name=? where sid=?`, name, sid)
	if err != nil {
		log.Fatal(err)
	} else {
		fmt.Println("Record update ")
	}
}

func GetAll() {
	rows, err := dbm.Query(`select * from student`)
	if err != nil {
		log.Fatal(err)
	}
	defer rows.Close()

	for rows.Next() {
		var sid int
		var name, course string
		var createdAt sql.NullString
		if err := rows.Scan(&sid, &name, &course, &createdAt); err != nil {
			log.Fatal(err)
		}

		fmt.Println("Student ID:", sid)
		fmt.Println("Student name:", name)
		fmt.Println("Student course:", course)
		if createdAt.Valid {
			fmt.Println("Created at:", createdAt.String)
		} else {
			fmt.Println("Created at: NULL")
		}
	}
	if err := rows.Err(); err != nil {
		log.Fatal(err)
	}
}

func DeleteStudent() {
	result, err := dbm.Exec(`DELETE FROM student WHERE sid IN (?, ?, ?)`, 7, 8, 9)
	if err != nil {
		log.Fatal(err)
	}
	rows, _ := result.RowsAffected()
	fmt.Printf("Deleted %d record(s) for sids: 7,8,9\n", rows)
	fmt.Println("Records deleted for sids:", rows)

}

func main() {
	ConnectDB()
	CreateTable()

	for {
		var use int
		fmt.Println("\n1: Insert | 2: Update | 3: Delete | 4: Get All | 5: Exit")
		fmt.Print("Enter your choice: ")
		fmt.Scan(&use)

		switch use {
		case 1:
			InsertInfo()
		case 2:
			UpdateInfo()
		case 3:
			DeleteStudent()
		case 4:
			GetAll()
		default:
			fmt.Println("Exiting...")
			defer dbm.Close()
			return
		}
	}
}
