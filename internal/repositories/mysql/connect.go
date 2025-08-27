package mysql

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/go-sql-driver/mysql"
)

var DB *sql.DB

func ConnectMySQL() (*sql.DB, error) {

	dsn := LoadConfig().GetMariaDBURL()
	fmt.Println("dsn:", dsn)
	var err error
	DB, err = sql.Open("mysql", dsn)
	if err != nil {
		log.Fatalf("Unable to connect to database: %v", err)
		return nil, err
	}

	err = DB.Ping()
	if err != nil {
		log.Fatalf("Could not ping database: %v", err)
		return nil, err
	}

	log.Println("✅ Connected to MySQL/MariaDB successfully")
	return DB, nil
}
