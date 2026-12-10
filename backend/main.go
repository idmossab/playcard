package main

import (
	"log"
	"net/http"

	"panda-land/db"
)

func main() {
	conn, err := db.Open("panda.db")
	if err != nil {
		log.Fatal("database: ", err)
	}
	defer conn.Close()
	log.Println("database ready")

	mux := http.NewServeMux()

	log.Println("server running on :8000")
	log.Fatal(http.ListenAndServe(":8000", mux))
}
