package db

import (
	"database/sql"

	_ "modernc.org/sqlite"
)

func OpenDatabase(dbPath string) (*sql.DB, error) {

	db, err := sql.Open("sqlite", dbPath)

	if err != nil {
		return nil, err
	}

	if err := db.Ping(); err != nil {
		return nil, err
	}

	db.Exec("PRAGMA foreign_keys=ON")
	db.Exec("PRAGMA journal_mode=WAL")

	println(db)

	return db, nil
}
