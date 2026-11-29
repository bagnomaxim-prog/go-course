package main

import (
	"database/sql"
	"errors"
	"fmt"

	_ "modernc.org/sqlite"
)

func main() {
	db, err := sql.Open("sqlite", "games.db")
	if err != nil {
		fmt.Println("Ошбика", err)
		return
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		fmt.Println("нет связи:", err)
		return
	}
	fmt.Println("подключились")

	_, err = db.Exec(`
    CREATE TABLE IF NOT EXISTS games (
        name TEXT,
        year INTEGER
    )`)
	if err != nil {
		fmt.Println("таблица не создалась:", err)
		return
	}

	_, err = db.Exec(
		"INSERT INTO games (name, year) VALUES (?, ?)",
		"CSGO", 2014,
	)
	if err != nil {
		fmt.Println("запись не удалась:", err)
		return
	}

	var year int
	err = db.QueryRow("SELECT year FROM games WHERE name = ?", "CSGO").Scan(&year)
	if errors.Is(err, sql.ErrNoRows) {
		fmt.Println("Ошибка вывода года игры ")
	} else if err != nil {
		fmt.Println("другая ошибка:", err)
	}
	fmt.Println("Год: ", year)

	err = db.QueryRow("SELECT year FROM games WHERE name = ?", "DOTA2").Scan(&year)
	if errors.Is(err, sql.ErrNoRows) {
		fmt.Println("Ошибка вывода года игры ")
		return
	} else if err != nil {
		fmt.Println("другая ошибка:", err)
	}
	fmt.Println("Год: ", year)

}
