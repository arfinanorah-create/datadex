package main

import (
	"log"
	"net/http"
	"os"
)

var apiKey string

func main() {
	apiKey = os.Getenv("RAWG_API_KEY")
	if apiKey == "" {
		log.Fatal("La variable d'environnement RAWG_API_KEY est vide")
	}

	mux := http.NewServeMux()
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))
	mux.HandleFunc("/", homeHandler)

	log.Println("Serveur lancé sur http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
