package database

import (
	"database/sql"
	"fmt"

	_ "github.com/go-sql-driver/mysql"
)

var DB *sql.DB

// Connect opens a MySQL connection using DSN from environment or parameter.
func Connect(dsn string) error {
	var err error
	DB, err = sql.Open("mysql", dsn)
	if err != nil {
		return fmt.Errorf("sql.Open: %w", err)
	}
	if err = DB.Ping(); err != nil {
		return fmt.Errorf("db ping: %w", err)
	}
	return nil
}
