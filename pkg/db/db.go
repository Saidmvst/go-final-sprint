package db

import (
	"database/sql"
	"os"

	_ "github.com/mattn/go-sqlite3"
)

var db *sql.DB

func Init(dbfile string) error {
	if _, err := os.Stat(dbfile); os.IsNotExist(err) {
		f, err := os.Create(dbfile)
		if err != nil {
			return err
		}
		f.Close()
	}
	var err error
	db, err = sql.Open("sqlite3", dbfile)
	if err != nil {
		return err
	}
	schema := `
CREATE TABLE IF NOT EXISTS scheduler (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    date CHAR(8) NOT NULL DEFAULT "",
    comment TEXT NOT NULL DEFAULT "",
    title VARCHAR(255) NOT NULL DEFAULT "",
    repeat VARCHAR(255) NOT NULL DEFAULT ""
);`
	_, err = db.Exec(schema)
	return err
}
