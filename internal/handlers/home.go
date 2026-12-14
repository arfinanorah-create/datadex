package main

import (
	"log"
	"net/http"
)

func homeHandler(w http.ResponseWriter, r *http.Request) {
	// "/" capte toutes les routes inconnues, donc on vérifie
	if r.URL.Path != "/" {
		renderError(w, http.StatusNotFound, "Cette page n'existe pas.")
		return
	}

	games, err := GetGames()
	if err != nil {
		log.Println(err)
		renderError(w, http.StatusServiceUnavailable, "Le service de jeux est indisponible, réessaie plus tard.")
		return
	}

	render(w, "home.html", games)
}
