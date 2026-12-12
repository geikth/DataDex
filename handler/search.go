package handler

import (
	"data/api"
	"net/http"
	"strings"
)

// Search recherche des animes dans leur titre et leur synopsis.
func (h *Handler) Search(w http.ResponseWriter, r *http.Request) {

	// Récupère le texte saisi dans le formulaire.
	query := strings.TrimSpace(r.URL.Query().Get("q"))

	// Si la recherche est vide, on affiche une liste vide.
	if query == "" {
		data := PageData{
			Title: "Recherche",
			Data: ListData{
				BasePath:   "/search",
				Query:      query,
				Items:      []api.Anime{},
				Favorites:  h.favoritesSnapshot(),
				CurrentURL: r.URL.RequestURI(),
			},
		}

		h.Render(w, "search", data)
		return
	}

	// Récupère les animes du classement MAL.
	animes, err := h.apiClient.Ranking()
	if err != nil {
		h.ShowError(
			w,
			http.StatusBadGateway,
			"Impossible de récupérer les animes depuis MyAnimeList",
		)
		return
	}

	// Prépare la recherche sans tenir compte des majuscules.
	recherche := strings.ToLower(query)

	// Filtre les animes en comparant leur titre et leur synopsis.
	var resultats []api.Anime

	for _, anime := range animes {
		titre := strings.ToLower(anime.Title)
		synopsis := strings.ToLower(anime.Synopsis)

		if strings.Contains(titre, recherche) ||
			strings.Contains(synopsis, recherche) {
			resultats = append(resultats, anime)
		}
	}

	// Prépare les données à transmettre au template.
	data := PageData{
		Title: "Recherche",
		Data: ListData{
			BasePath:   "/search",
			Query:      query,
			Total:      len(resultats),
			Items:      resultats,
			Favorites:  h.favoritesSnapshot(),
			CurrentURL: r.URL.RequestURI(),
		},
	}

	// Affiche les résultats.
	h.Render(w, "search", data)
}
