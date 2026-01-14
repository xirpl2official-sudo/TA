package database

import (
	"database/sql"
	"log"
	_ "github.com/lib/pq"
)

var DB *sql.DB

func InitDB() {
	var err error
	connStr := "user=postgres password=fika dbname=absensi_sholat_db sslmode=disable"
	DB, err = sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal("Gagal membuka koneksi ke database:", err)
	}

	if err := DB.Ping(); err != nil {
		log.Fatal("Gagal terhubung ke database:", err)
	}

	log.Println("✓ Terhubung ke PostgreSQL!")
	
	var count int
	err = DB.QueryRow("SELECT COUNT(*) FROM siswa").Scan(&count)
	if err != nil {
		log.Printf("Warning: Error query tabel siswa: %v", err)
	} else {
		log.Printf("✓ Tabel siswa: %d record", count)
	}
	
	err = DB.QueryRow("SELECT COUNT(*) FROM akun_login").Scan(&count)
	if err != nil {
		log.Printf("Warning: Error query tabel akun_login: %v", err)
	} else {
		log.Printf("✓ Tabel akun_login: %d record", count)
	}
}

func CloseDB() {
	if DB != nil {
		DB.Close()
	}
}