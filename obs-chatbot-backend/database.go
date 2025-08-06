package main

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/go-sql-driver/mysql"
)

var db *sql.DB

func initDB() {
	dsn := "obs_user:616161@tcp(127.0.0.1:3307)/obs_db?parseTime=true"

	var err error
	db, err = sql.Open("mysql", dsn)
	if err != nil {
		log.Fatalf("Veritabanı açılamadı: %v", err)
	}

	err = db.Ping()
	if err != nil {
		log.Fatalf("Veritabanına bağlanılamadı: %v", err)
	}

	fmt.Println("Veritabanına başarıyla bağlanıldı!")
}