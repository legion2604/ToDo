package connectDB

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/lib/pq"
)

var DB *sql.DB

func InitDB() {
	connStr := "host=localhost port=5432 user=postgres password=1111 dbname=tododb sslmode=disable"
	var err error
	DB, err = sql.Open("postgres", connStr) // присваиваем глобальной переменной
	if err != nil {
		log.Fatal(err)
	}

	if err = DB.Ping(); err != nil {
		log.Fatal(err)
	}

	fmt.Println("Successfully connected to PostgresSQL!")
}
