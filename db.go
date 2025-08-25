package main

import (
	"database/sql"
	"log"

	_ "github.com/mattn/go-sqlite3"
)

var db *sql.DB

func initDB() {
	var err error
	db, err = sql.Open("sqlite3", "./system_monitor.db")
	if err != nil {
		log.Fatalf("Failed to open database: %v", err)
	}

	schema := `
    CREATE TABLE IF NOT EXISTS ram_logs (
        id INTEGER PRIMARY KEY AUTOINCREMENT,
        timestamp TEXT NOT NULL,
        total_gb REAL,
        free_gb REAL,
        used_percent REAL
    );
    CREATE TABLE IF NOT EXISTS cpu_logs (
        id INTEGER PRIMARY KEY AUTOINCREMENT,
        timestamp TEXT NOT NULL,
        cpu_index INTEGER,
        usage_percent REAL
    );
    CREATE TABLE IF NOT EXISTS disk_logs (
        id INTEGER PRIMARY KEY AUTOINCREMENT,
        timestamp TEXT NOT NULL,
        mountpoint TEXT,
        total_gb REAL,
        free_gb REAL,
        used_percent REAL
    );
    `
	_, err = db.Exec(schema)
	if err != nil {
		log.Fatalf("Failed to execute schema: %v", err)
	}
}
