package database

import (
	"database/sql"
	"log"
	"os"

	_ "github.com/lib/pq"

	loadenv "opd/loadenv"
)

var Db *sql.DB

func ConnectDB() *sql.DB {
	if Db != nil {
		return Db
	}

	env := os.Getenv("SELECT_START_DB")
	log.Printf("[DB] โหมด: %s", env)

	dbURL := loadenv.LoadDBURL()
	if dbURL == "" {
		log.Fatalf("[DB] DB_URL_%s ไม่ได้ตั้งค่า", env)
	}

	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatalf("[DB] เปิด connection ไม่สำเร็จ: %v", err)
	}
	if err = db.Ping(); err != nil {
		log.Fatalf("[DB] เชื่อมต่อฐานข้อมูลไม่สำเร็จ: %v", err)
	}

	Db = db
	log.Println("[DB] เชื่อมต่อฐานข้อมูลสำเร็จ ✓")
	return Db
}
