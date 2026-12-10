package handler

import (
	"data/api"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
)

// FavoritesData représente les données enregistrées dans le fichier JSON.
type FavoritesData struct {
	Favorites []int `json:"favorites"`
}

// favoritesFile indique l'emplacement du fichier de sauvegarde.
const favoritesFile = "data/favorites.json"

// LoadFavorites charge les identifiants des animes favoris depuis le fichier JSON.
func LoadFavorites() ([]int, error) {
	// Vérifie si le fichier existe.
	_, err := os.Stat(favoritesFile)

	// Si le fichier n'existe pas, on retourne une liste vide.
	if os.IsNotExist(err) {
		return []int{}, nil
	}

	// Si une autre erreur survient pendant la vérification.
	if err != nil {
		return nil, fmt.Errorf("impossible de vérifier le fichier des favoris : %w", err)
	}

	// Lit le contenu du fichier.
	contenu, err := os.ReadFile(favoritesFile)
	if err != nil {
		return nil, fmt.Errorf("impossible de lire les favoris : %w", err)
	}

	// Convertit le JSON en structure Go.
	var donnees FavoritesData
	if err := json.Unmarshal(contenu, &donnees); err != nil {
		return nil, fmt.Errorf("impossible de décoder les favoris : %w", err)
	}

	return donnees.Favorites, nil
}

// SaveFavorites enregistre les identifiants des animes favoris dans le fichier JSON.
func SaveFavorites(favorites []int) error {
	// Crée le dossier data s'il n'existe pas encore.
	if err := os.MkdirAll("data", 0755); err != nil {
		return fmt.Errorf("impossible de créer le dossier data : %w", err)
	}

	// Prépare la structure qui sera convertie en JSON.
	donnees := FavoritesData{
		Favorites: favorites,
	}

	// Convertit les données Go en JSON lisible.
	contenu, err := json.MarshalIndent(donnees, "", "  ")
	if err != nil {
		return fmt.Errorf("impossible de convertir les favoris en JSON : %w", err)
	}

	// Écrit les données dans le fichier.
	if err := os.WriteFile(favoritesFile, contenu, 0644); err != nil {
		return fmt.Errorf("impossible d'enregistrer les favoris : %w", err)
	}

	return nil
}

// AddFavorite ajoute un anime aux favoris.
func (h *Handler) AddFavorite(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.FormValue("id"))
	if err != nil || id <= 0 {
		http.Error(w, "Identifiant invalide", http.StatusBadRequest)
		return
	}

	// Protège toute l'opération pour éviter les conflits entre visiteurs.
	h.favoritesMu.Lock()

	// Charge les favoris enregistrés.
	favoris, err := LoadFavorites()
	if err != nil {
		h.favoritesMu.Unlock()
		h.ShowError(w, http.StatusInternalServerError, "Impossible de charger les favoris")
		return
	}

	// Vérifie que l'anime n'est pas déjà présent.
	dejaPresent := false
	for _, favori := range favoris {
		if favori == id {
			dejaPresent = true
			break
		}
	}

	// Ajoute et enregistre uniquement si nécessaire.
	if !dejaPresent {
		favoris = append(favoris, id)

		if err := SaveFavorites(favoris); err != nil {
			h.favoritesMu.Unlock()
			h.ShowError(w, http.StatusInternalServerError, "Impossible d'enregistrer les favoris")
			return
		}
	}

	// Met à jour la map en mémoire.
	h.favorites[id] = true

	// Libère le verrou.
	h.favoritesMu.Unlock()

	// Détermine la page vers laquelle rediriger le visiteur.
	next := r.FormValue("next")
	if next == "" || !strings.HasPrefix(next, "/") || strings.HasPrefix(next, "//") {
		next = "/favorites"
	}

	http.Redirect(w, r, next, http.StatusSeeOther)
}

// RemoveFavorite retire un anime des favoris.
func (h *Handler) RemoveFavorite(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.FormValue("id"))
	if err != nil || id <= 0 {
		http.Error(w, "Identifiant invalide", http.StatusBadRequest)
		return
	}

	// Protège toute l'opération contre les modifications simultanées.
	h.favoritesMu.Lock()

	// Charge les favoris enregistrés.
	favoris, err := LoadFavorites()
	if err != nil {
		h.favoritesMu.Unlock()
		h.ShowError(w, http.StatusInternalServerError, "Impossible de charger les favoris")
		return
	}

	// Construit une nouvelle liste sans l'anime sélectionné.
	nouvelleListe := make([]int, 0, len(favoris))
	for _, favori := range favoris {
		if favori != id {
			nouvelleListe = append(nouvelleListe, favori)
		}
	}

	// Enregistre la nouvelle liste dans le fichier JSON.
	if err := SaveFavorites(nouvelleListe); err != nil {
		h.favoritesMu.Unlock()
		h.ShowError(w, http.StatusInternalServerError, "Impossible d'enregistrer les favoris")
		return
	}

	// Met à jour la map en mémoire.
	delete(h.favorites, id)

	// Libère le verrou.
	h.favoritesMu.Unlock()

	// Détermine la page vers laquelle rediriger le visiteur.
	next := r.FormValue("next")
	if next == "" || !strings.HasPrefix(next, "/") || strings.HasPrefix(next, "//") {
		next = "/favorites"
	}

	http.Redirect(w, r, next, http.StatusSeeOther)
}

// Favorites affiche la liste des animes enregistrés dans les favoris.
func (h *Handler) Favorites(w http.ResponseWriter, r *http.Request) {
	// Récupère une copie sécurisée des favoris.
	favorisMap := h.favoritesSnapshot()

	// Prépare la liste des animes.
	var animes []api.Anime

	// Récupère les identifiants des favoris.
	for id := range favorisMap {
		anime, err := h.apiClient.Details(id)
		if err != nil {
			h.ShowError(w, http.StatusBadGateway, "Impossible de récupérer les animes favoris")
			return
		}

		animes = append(animes, *anime)
	}

	// Prépare les données nécessaires au template.
	data := PageData{
		Title: "Mes favoris",
		Data: ListData{
			Items:     animes,
			Favorites: favorisMap,
			Total:     len(animes),
		},
	}

	// Affiche le template favorites.html.
	h.Render(w, "favorites", data)
}

// favoritesSnapshot retourne une copie sécurisée des favoris.
func (h *Handler) favoritesSnapshot() map[int]bool {
	h.favoritesMu.RLock()
	defer h.favoritesMu.RUnlock()

	favoris := make(map[int]bool, len(h.favorites))
	for id, present := range h.favorites {
		favoris[id] = present
	}

	return favoris
}
