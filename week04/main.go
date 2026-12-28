package main

import (
	"log"
	"net/http"
)

func health(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain")
	w.Write([]byte("ok"))
}

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", health)

	log.Println("Server started: http://localhost:8081")
	log.Fatal(http.ListenAndServe(":8081", mux))
}
