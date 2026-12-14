package handler

import (
	"data/api"
	"net/http"
	"strconv"
	"time"
)

type SeasonData struct {
	Year        int
	MaxYear     int
	Season      string
	SeasonLabel string
	Seasons     []SelectOption
	Items       []api.Anime
	Total       int
	Favorites   map[int]bool
	CurrentURL  string
}

// seasonOptions liste les quatre saisons
var seasonOptions = []SelectOption{
	{Value: "winter", Label: "Hiver"},
	{Value: "spring", Label: "Printemps"},
	{Value: "summer", Label: "Été"},
	{Value: "fall", Label: "Automne"},
}

// currentSeason retourne la saison correspondant a la date
func currentSeason(date time.Time) string {
	switch {
	case date.Month() <= time.March:
		return "winter"
	case date.Month() <= time.June:
		return "spring"
	case date.Month() <= time.September:
		return "summer"
	default:
		return "fall"
	}
}

// seasonLabel retourne le nom français d'une saison
func seasonLabel(season string) string {
	for _, option := range seasonOptions {
		if option.Value == season {
			return option.Label
		}
	}
	return ""
}

// Season affiche les animes d'une saison 
func (h *Handler) Season(w http.ResponseWriter, r *http.Request) {

	// Par défaut, on affiche la saison en cours.
	now := time.Now()
	year := now.Year()
	season := currentSeason(now)

	// Récupère l'année demandée
	if valeur := r.URL.Query().Get("year"); valeur != "" {
		nombre, err := strconv.Atoi(valeur)
		if err != nil || nombre < 1960 || nombre > now.Year()+1 {
			h.ShowError(w, http.StatusBadRequest, "Année invalide")
			return
		}
		year = nombre
	}

	// Récupère la saison demandée
	if valeur := r.URL.Query().Get("season"); valeur != "" {
		if seasonLabel(valeur) == "" {
			h.ShowError(w, http.StatusBadRequest, "Saison invalide")
			return
		}
		season = valeur
	}

	// Récupère les animes de la saison
	animes, err := h.apiClient.Season(year, season)
	if err != nil {
		h.ShowError(
			w,
			http.StatusBadGateway,
			"Impossible de récupérer les animes de la saison depuis MyAnimeList",
		)
		return
	}

	// Prépare les données nécessaires au template
	data := PageData{
		Title: "Saison",
		Data: SeasonData{
			Year:        year,
			MaxYear:     now.Year() + 1,
			Season:      season,
			SeasonLabel: seasonLabel(season),
			Seasons:     seasonOptions,
			Items:       animes,
			Total:       len(animes),
			Favorites:   h.favoritesSnapshot(),
			CurrentURL:  r.URL.RequestURI(),
		},
	}

	// Affiche le template season.html
	h.Render(w, "season", data)
}