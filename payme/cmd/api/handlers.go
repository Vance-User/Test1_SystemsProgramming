package main

import (
	"encoding/json"
	"net/http"

	"payme/internal/validator"
)

type Bill struct {
	ID     int     `json:"id"`
	Name   string  `json:"name"`
	Amount float64 `json:"amount"`
}

func (app *application) billsHandler(w http.ResponseWriter, r *http.Request) {

	// Allow frontend requests (CORS fix)
	w.Header().Set("Access-Control-Allow-Origin", "*")
w.Header().Set("Access-Control-Allow-Methods", "GET, POST, DELETE, OPTIONS")
w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

if r.Method == http.MethodOptions {
	return
}

	// ======================
	// POST (CREATE BILL)
	// ======================
	if r.Method == http.MethodPost {
		var bill Bill

		err := json.NewDecoder(r.Body).Decode(&bill)
		if err != nil {
			http.Error(w, "Invalid JSON", 400)
			return
		}

		// ✅ Validation
		v := validator.New()
		v.Check(bill.Name != "", "name", "must be provided")
		v.Check(bill.Amount > 0, "amount", "must be greater than 0")

		if !v.Valid() {
			w.WriteHeader(422)
			json.NewEncoder(w).Encode(v.Errors)
			return
		}

		query := `
			INSERT INTO bills (name, amount)
			VALUES ($1, $2)
			RETURNING id`

		err = app.db.QueryRow(query, bill.Name, bill.Amount).Scan(&bill.ID)
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}

		w.WriteHeader(201)
		json.NewEncoder(w).Encode(bill)
		return
	}

	// ======================
	// GET (READ ALL BILLS)
	// ======================
	if r.Method == http.MethodGet {
		rows, err := app.db.Query("SELECT id, name, amount FROM bills")
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		defer rows.Close()

		var bills []Bill

		for rows.Next() {
			var b Bill
			err := rows.Scan(&b.ID, &b.Name, &b.Amount)
			if err != nil {
				http.Error(w, err.Error(), 500)
				return
			}
			bills = append(bills, b)
		}

		json.NewEncoder(w).Encode(bills)
		return
	}

	// ======================
	// DELETE (REMOVE BILL)
	// ======================
	if r.Method == http.MethodDelete {
		id := r.URL.Query().Get("id")

		_, err := app.db.Exec("DELETE FROM bills WHERE id=$1", id)
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}

		w.WriteHeader(204)
		return
	}

	// ======================
	// METHOD NOT ALLOWED
	// ======================
	w.WriteHeader(405)
}