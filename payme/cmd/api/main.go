package main

import (
	"database/sql"
	"log"
	"net/http"

	_ "github.com/lib/pq"
)

type application struct {
	db *sql.DB
}

func main() {
	db, err := sql.Open("postgres", "postgres://payme_user:password123@localhost/payme?sslmode=disable")
	if err != nil {
		log.Fatal(err)
	}

	app := &application{
		db: db,
	}

	mux := http.NewServeMux()

	// API route
	mux.HandleFunc("/bills", app.billsHandler)

	// Serve frontend (IMPORTANT)
	fs := http.FileServer(http.Dir("./frontend"))
	mux.Handle("/", fs)

	log.Println("Server running on :4000")
	err = http.ListenAndServe(":4000", mux)
	log.Fatal(err)
}