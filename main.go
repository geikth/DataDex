package main

import (
	"log"
	"net/http"
	"os"

	"data/api"
	"data/handler"
)

func main() {
	clientID := os.Getenv("MAL_CLIENT_ID")
	if clientID == "" {
		log.Fatal("variable d'environnement MAL_CLIENT_ID manquante")
	}

	client, err := api.NewClient(clientID)
	if err != nil {
		log.Fatal("client API : ", err)
	}

	h := handler.NewHandler(client)
	if err := h.LoadTemplates(); err != nil {
		log.Fatal(err)
	}

	mux := http.NewServeMux()

	// Sert les fichiers CSS depuis le dossier static.
	mux.Handle("/css/", http.StripPrefix("/css/", http.FileServer(http.Dir("static"))))

	h.RegisterRoutes(mux)

	log.Println("DataDex démarré sur http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
