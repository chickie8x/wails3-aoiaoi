package db

import (
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite"
)

func InitializeDatabase(db *sql.DB) error {
	_, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS users (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			username TEXT UNIQUE NOT NULL,
			password TEXT NOT NULL,
			role TEXT NOT NULL,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)
	`)
	if err != nil {
		return fmt.Errorf("failed to create users table: %w", err)
	}

	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS machines (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL,
			type TEXT NOT NULL,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)
	`)
	if err != nil {
		return fmt.Errorf("failed to create machines table: %w", err)
	}

	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS lines (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL,
			value TEXT NOT NULL,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)
	`)
	if err != nil {
		return fmt.Errorf("failed to create lines table: %w", err)
	}

	err = InitMachines(db)
	if err != nil {
		return fmt.Errorf("failed to initialize machines: %w", err)
	}

	err = InitLines(db)
	if err != nil {
		return fmt.Errorf("failed to initialize lines: %w", err)
	}

	return nil
}

func InitMachines(db *sql.DB) error {
	_, err := db.Exec(`
		INSERT OR IGNORE INTO machines (name, type) VALUES 
		('HOLLY', 'AOI'),
		('JUTZE-V1', 'AOI'),
		('TRI', 'AOI'),
		('SPI-KY', 'SPI')
	`)
	if err != nil {
		return fmt.Errorf("failed to insert default machines: %w", err)
	}

	return nil
}

func InitLines(db *sql.DB) error {
	_, err := db.Exec(`
		INSERT OR IGNORE INTO lines (name, value) VALUES 
		('SMTVG01', 'SMTVG01'),
		('SMTVG02', 'SMTVG02'),
		('SMTVG03', 'SMTVG03'),
		('SMTVG04', 'SMTVG04'),
		('SMTVG05', 'SMTVG05'),
		('SMTVG06', 'SMTVG06'),
		('SMTVG07', 'SMTVG07'),
		('SMTVG08', 'SMTVG08'),
		('SMTVG09', 'SMTVG09'),
		('SMTVG10', 'SMTVG10')
	`)
	if err != nil {
		return fmt.Errorf("failed to insert default lines: %w", err)
	}

	return nil
}
