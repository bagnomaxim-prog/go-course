package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"

	_ "modernc.org/sqlite"
)

var counter int
var mu sync.Mutex
var db *sql.DB

func hello(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Привет")
	mu.Lock()
	counter++
	mu.Unlock()
}

func bye(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Пока")
}

func stuff(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Ссылки не существует")
}

func metrics(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	count := counter
	mu.Unlock()
	fmt.Fprintf(w, "hello_requests_total %d\n", count)
}

func game(w http.ResponseWriter, r *http.Request) {
	nameSearch := r.URL.Query().Get("name")

	var year int
	err := db.QueryRow("SELECT year FROM games WHERE name = ?", nameSearch).Scan(&year)
	if err != nil {
		fmt.Fprintln(w, "Такой игры нет! Ошибка: ", err)
		return
	}
	type Game struct {
		Name string `json:"name"`
		Year int    `json:"year"`
	}

	data, _ := json.Marshal(Game{Name: nameSearch, Year: year})
	fmt.Fprintln(w, string(data))
}

func main() {
	var err error
	db, err = sql.Open("sqlite", "games.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	if err = db.Ping(); err != nil {
		log.Fatal(err)
	}
	fmt.Println("подключились")

	mux := http.NewServeMux()
	mux.HandleFunc("/hello", hello)
	mux.HandleFunc("/bye", bye)
	mux.HandleFunc("/metrics", metrics)
	mux.HandleFunc("/game", game)
	mux.HandleFunc("/", stuff)

	http.ListenAndServe(":8080", mux)
}
