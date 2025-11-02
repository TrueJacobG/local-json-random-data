package main

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/brianvoe/gofakeit/v6"
)

type Person struct {
	Firstname string `json:"firstname"`
	Lastname  string `json:"lastname"`
	Age       int    `json:"age"`
	Gender    string `json:"gender"`
	SSN       string `json:"ssn"`
	Hobby     string `json:"hobby"`
}

func statusHandler(w http.ResponseWriter, r *http.Request) {
	println("/status")

	if r.URL.Path != "/status" {
		http.NotFound(w, r)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")

	resp := map[string]string{"status": "ok"}

	if err := json.NewEncoder(w).Encode(resp); err != nil {
		http.Error(w, "failed to encode response", http.StatusInternalServerError)
		return
	}
}

func personHandler(w http.ResponseWriter, r *http.Request) {
	println("Processing /person ...")

	if r.URL.Path != "/person" {
		http.NotFound(w, r)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")

	p := Person{
		Firstname: gofakeit.FirstName(),
		Lastname:  gofakeit.LastName(),
		Age:       gofakeit.Number(1, 100),
		Gender:    gofakeit.Gender(),
		SSN:       gofakeit.SSN(),
		Hobby:     gofakeit.Hobby(),
	}

	if err := json.NewEncoder(w).Encode(p); err != nil {
		http.Error(w, "failed to encode response", http.StatusInternalServerError)
		return
	}
}

func main() {
	gofakeit.Seed(time.Now().UnixNano())

	http.HandleFunc("/status", statusHandler)
	http.HandleFunc("/person", personHandler)

	addr := ":60001"
	log.Printf("Listening on %s\n", addr)
	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
