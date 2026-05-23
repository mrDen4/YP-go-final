package db

import (
	"database/sql"

	_ "modernc.org/sqlite"
)

var DB *sql.DB

const schema = `
	CREATE TABLE IF NOT EXISTS scheduler (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		date CHAR(8) NOT NULL DEFAULT "",
		title VARCHAR(255) NOT NULL DEFAULT "",
		comment TEXT,
		repeat VARCHAR(255) 
	);
	CREATE INDEX IF NOT EXISTS idx_date ON scheduler(date);
`

func Init(dbFile string) error {
	var err error

	DB, err = sql.Open("sqlite", dbFile)
	if err != nil {
		return err
	}

	var tableName string
	err = DB.QueryRow("SELECT name FROM sqlite_master WHERE type='table' AND name='scheduler'").Scan(&tableName)

	if err != nil {
		_, err = DB.Exec(schema)
		if err != nil {
			DB.Close()
			return err
		}
	}

	if err = DB.Ping(); err != nil {
		DB.Close()
		return err
	}

	return nil
}
