package db

import (
	"database/sql"
	"errors"
	"os"

	_ "modernc.org/sqlite"
)

const schema = `
CREATE TABLE scheduler (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    date CHAR(8) NOT NULL DEFAULT '',
    title VARCHAR(255) NOT NULL DEFAULT '',
    comment TEXT NOT NULL DEFAULT '',
    repeat VARCHAR(128) NOT NULL DEFAULT '' CHECK (length(repeat) <= 128)
);
CREATE INDEX scheduler_date ON scheduler (date);
`

var database *sql.DB

func Init(dbFile string) error {
	_, err := os.Stat(dbFile)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	install := errors.Is(err, os.ErrNotExist)

	database, err = sql.Open("sqlite", dbFile)
	if err != nil {
		return err
	}

	if install {
		_, err = database.Exec(schema)
	} else {
		err = database.Ping()
	}
	if err != nil {
		database.Close()
		return err
	}
	return nil
}

func Close() error {
	return database.Close()
}
