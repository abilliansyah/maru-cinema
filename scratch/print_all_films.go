//go:build ignore

package main

import (
	"database/sql"
	"fmt"
	_ "github.com/go-sql-driver/mysql"
)

func main() {
	db, err := sql.Open("mysql", "root:@tcp(127.0.0.1:3306)/film_api?parseTime=true")
	if err != nil {
		panic(err)
	}
	defer db.Close()

	rows, err := db.Query("SELECT id, slug, title, stream_url FROM films ORDER BY id ASC")
	if err != nil {
		panic(err)
	}
	defer rows.Close()

	fmt.Println("=== DAFTAR 45 FILM & STREAM URL TERKINI ===")
	for rows.Next() {
		var id int
		var slug, title, stream string
		rows.Scan(&id, &slug, &title, &stream)
		fmt.Printf("[%2d] %-30s | %s\n", id, slug, stream)
	}
}

