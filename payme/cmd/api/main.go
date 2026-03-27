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
	// Connect to PostgreSQL
	db, err := sql.Open("postgres", "postgres://payme_user:password123@localhost/payme?sslmode=disable")
	if err != nil {
		log.Fatal(err)
	}

	app := &application{
		db: db,
	}

	mux := http.NewServeMux()

	// ✅ Root route (no more 404)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("PayMe API is running 🚀"))
	})

	// ✅ Your API route
	mux.HandleFunc("/bills", app.billsHandler)

	log.Println("Server running on :4000")
	err = http.ListenAndServe(":4000", mux)
	log.Fatal(err)
}