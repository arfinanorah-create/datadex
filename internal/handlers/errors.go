package main

import (
	"html/template"
	"log"
	"net/http"
)

func render(w http.ResponseWriter, page string, data any) {
	tmpl, err := template.ParseFiles(
		"templates/layout.html",
		"templates/header.html",
		"templates/footer.html",
		"templates/"+page,
	)
	if err != nil {
		log.Println("erreur template :", err)
		http.Error(w, "Erreur interne", http.StatusInternalServerError)
		return
	}
	if err := tmpl.ExecuteTemplate(w, "layout", data); err != nil {
		log.Println("erreur d'affichage :", err)
	}
}

type ErrorData struct {
	Status  int
	Message string
}

func renderError(w http.ResponseWriter, status int, message string) {
	w.WriteHeader(status)
	render(w, "404.html", ErrorData{Status: status, Message: message})
}
