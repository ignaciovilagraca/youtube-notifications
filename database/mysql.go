package database

import (
	"database/sql"
	"fmt"
	"log"
	"youtube-notifications/config"

	"github.com/go-sql-driver/mysql"
)

var DB *sql.DB

func InitDatabase() {
	// Capture connection properties.
	cfg := mysql.Config{
		User:                 config.MustGet("YOUTUBE_NOTIFICATIONS_DB_USER"),
		Passwd:               config.MustGet("YOUTUBE_NOTIFICATIONS_DB_PASSWORD"),
		Net:                  "tcp",
		Addr:                 config.MustGet("YOUTUBE_NOTIFICATIONS_DB_ADDR"),
		DBName:               config.MustGet("YOUTUBE_NOTIFICATIONS_DB_NAME"),
		ParseTime:            true,
		AllowNativePasswords: true,
	}
	// Get a database handle.
	var err error
	DB, err = sql.Open("mysql", cfg.FormatDSN())
	if err != nil {
		log.Fatal(err)
	}

	pingErr := DB.Ping()
	if pingErr != nil {
		log.Fatal(pingErr)
	}
	fmt.Println("Connected!")
}
