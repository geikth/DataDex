package handler

import (
	"data/api"
	"sort"
	"strings"
)

// FilterByGenre conserve uniquement les animes correspondant au genre choisi.
func FilterByGenre(animes []api.Anime, genre string) []api.Anime {

	// Si aucun genre n'est sélectionné, on conserve tous les animes.
	if genre == "" {
		return animes
	}

	var resultats []api.Anime

	// Parcourt chaque anime.
	for _, anime := range animes {

		// Parcourt les genres de cet anime.
		for _, g := range anime.Genres {

			// Compare les genres sans tenir compte des majuscules.
			if strings.EqualFold(g.Name, genre) {
				resultats = append(resultats, anime)
				break
			}
		}
	}

	return resultats
}

// FilterByType conserve uniquement les animes correspondant au type choisi.
func FilterByType(animes []api.Anime, mediaType string) []api.Anime {

	// Si aucun type n'est sélectionné, on conserve tous les animes.
	if mediaType == "" {
		return animes
	}

	var resultats []api.Anime

	// Parcourt chaque anime.
	for _, anime := range animes {

		// Compare les types sans tenir compte des majuscules.
		if strings.EqualFold(anime.MediaType, mediaType) {
			resultats = append(resultats, anime)
		}
	}

	return resultats
}

// FilterByStatus conserve uniquement les animes correspondant au statut choisi.
func FilterByStatus(animes []api.Anime, status string) []api.Anime {

	// Si aucun statut n'est sélectionné, on conserve tous les animes.
	if status == "" {
		return animes
	}

	var resultats []api.Anime

	// Parcourt chaque anime.
	for _, anime := range animes {

		// Compare les statuts sans tenir compte des majuscules.
		if strings.EqualFold(anime.Status, status) {
			resultats = append(resultats, anime)
		}
	}

	return resultats
}

// GetAvailableGenres récupère tous les genres présents dans la collection.
func GetAvailableGenres(animes []api.Anime) []string {

	genresMap := make(map[string]bool)

	// Parcourt tous les animes.
	for _, anime := range animes {

		// Parcourt les genres de chaque anime.
		for _, genre := range anime.Genres {
			genresMap[genre.Name] = true
		}
	}

	var genres []string

	// Transforme les clés de la map en liste.
	for genre := range genresMap {
		genres = append(genres, genre)
	}

	// Trie les genres par ordre alphabétique.
	sort.Strings(genres)

	return genres
}

// GetAvailableTypes récupère tous les types présents dans la collection.
func GetAvailableTypes(animes []api.Anime) []SelectOption {

	typesMap := make(map[string]bool)

	// Parcourt tous les animes.
	for _, anime := range animes {
		if anime.MediaType != "" {
			typesMap[anime.MediaType] = true
		}
	}

	var types []SelectOption

	// Transforme les types uniques en options.
	for mediaType := range typesMap {
		types = append(types, SelectOption{
			Value: mediaType,
			Label: strings.ToUpper(mediaType),
		})
	}

	// Trie les types par ordre alphabétique.
	sort.Slice(types, func(i, j int) bool {
		return types[i].Value < types[j].Value
	})

	return types
}

// GetAvailableStatuses récupère tous les statuts présents dans la collection.
func GetAvailableStatuses(animes []api.Anime) []SelectOption {

	statutsMap := make(map[string]bool)

	// Parcourt tous les animes.
	for _, anime := range animes {
		if anime.Status != "" {
			statutsMap[anime.Status] = true
		}
	}

	var statuts []SelectOption

	// Transforme les statuts uniques en options.
	for status := range statutsMap {
		statuts = append(statuts, SelectOption{
			Value: status,
			Label: strings.ReplaceAll(status, "_", " "),
		})
	}

	// Trie les statuts par ordre alphabétique.
	sort.Slice(statuts, func(i, j int) bool {
		return statuts[i].Value < statuts[j].Value
	})

	return statuts
}
