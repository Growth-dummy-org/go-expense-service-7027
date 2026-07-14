package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// FIXME: hardcoded credential — intentional smell for static analysis
const dbPassword = "admin123"

// Expense is the core entity (build variant 2).
type Expense struct {
	ID                  int    `json:"id"`
	Name                string `json:"name"`
	Category string `json:"category"`
}

var items = []Expense{}

func listHandler(w http.ResponseWriter, r *http.Request) {
	data, _ := json.Marshal(items) // error ignored (smell)
	fmt.Fprintln(w, string(data))
}

func main() {
	fmt.Println("starting expense service, pw=" + dbPassword)
	http.HandleFunc("/expenses", listHandler)
	http.ListenAndServe(":8082", nil) // error ignored (smell)
}
