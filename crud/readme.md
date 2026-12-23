# Student Management CLI (Go + MySQL)

A simple command-line CRUD (Create, Read, Update, Delete) application built with **Go** and **MySQL** using the `database/sql` package and `github.com/go-sql-driver/mysql`.

## Features

* Connects to a local MySQL database (`student`).
* Automatically creates the `student` table if it does not exist.
* Interactive terminal menu running in a loop:
  * **Insert** a student record
  * **Update** a student record
  * **Delete** multiple student records by ID
  * **Get All** student records
  * **Exit** the application cleanly

## Prerequisites

* [Go](https://go.dev/dl/) (1.18+ recommended)
* [MySQL Server](https://dev.mysql.com/downloads/mysql/) running on `127.0.0.1:3306`

## Database Setup

Before running the program, create the `student` database in MySQL:

```sql
CREATE DATABASE IF NOT EXISTS student;
```

The application automatically creates the `student` table on startup with the following schema:

```sql
CREATE TABLE IF NOT EXISTS student (
    sid INT AUTO_INCREMENT,
    name TEXT NOT NULL,
    course TEXT NOT NULL,
    created_at DATETIME,
    PRIMARY KEY (sid)
);
```

## Installation & Setup

1. Initialize a Go module (if you haven't already):

   ```bash
   go mod init student-cli
   ```

2. Install the MySQL driver:

   ```bash
   go get github.com/go-sql-driver/mysql
   ```

3. Update the MySQL connection string (DSN) in `ConnectDB()` if your username, password, host, or port differs:

   ```go
   db, err := sql.Open("mysql", "username:password@tcp(127.0.0.1:3306)/student")
   ```

   > **Note:** If your password contains special characters like `@`, URL-encode them (e.g., `%40`) to prevent connection parsing issues.

## Usage

Run the application:

```bash
go run main.go
```

You will see the interactive menu:

```text
MYSQL Connected...
Successfully Created table

1: Insert | 2: Update | 3: Delete | 4: Get All | 5: Exit
Enter your choice:
```

### Menu Options

| Option | Function | Description |
| :--- | :--- | :--- |
| `1` | `InsertInfo()` | Inserts a hardcoded student record (`Vikash`, `B.A`) with the current timestamp and prints the generated `sid`. |
| `2` | `UpdateInfo()` | Updates the name of the student with `sid = 10` to `Ajay`. |
| `3` | `DeleteStudent()` | Deletes student records with `sid` in `(7, 8, 9)` and displays the number of affected rows. |
| `4` | `GetAll()` | Retrieves and prints all records from the `student` table (handles `NULL` values for `created_at`). |
| `5` (or other) | Exit | Closes the database connection and exits the program. |

## Code Structure

* `ConnectDB()`: Opens the connection to the MySQL `student` database and assigns it to the global `dbm` variable.
* `CreateTable()`: Executes `CREATE TABLE IF NOT EXISTS student (...)` to ensure the table exists.
* `InsertInfo()`: Inserts a new row into `student` using parameterized queries (`?`).
* `UpdateInfo()`: Updates an existing student's `name` based on `sid`.
* `GetAll()`: Queries all rows from `student`, iterates through them with `rows.Next()`, and safely scans `created_at` using `sql.NullString`.
* `DeleteStudent()`: Removes multiple rows using `IN (?, ?, ?)` and checks `result.RowsAffected()`.
* `main()`: Initializes the database and table, then runs an infinite loop displaying the CLI menu and handling user choices with `fmt.Scan` and a `switch` statement.
