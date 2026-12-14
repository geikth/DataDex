package handler

import "data/api"

// Paginate découpe une liste d'animes pour afficher uniquement une page.
func Paginate(animes []api.Anime, page int, perPage int) ([]api.Anime, int) {

	// Évite les valeurs incorrectes.
	if perPage <= 0 {
		perPage = 20
	}

	if page < 1 {
		page = 1
	}

	// Calcule le nombre total de pages.
	totalPages := (len(animes) + perPage - 1) / perPage

	// Si la collection est vide, retourne une liste vide.
	if totalPages == 0 {
		return []api.Anime{}, 0
	}

	// Empêche de demander une page inexistante.
	if page > totalPages {
		page = totalPages
	}

	// Calcule les indices de début et de fin.
	start := (page - 1) * perPage
	end := start + perPage

	// Évite de dépasser la taille de la collection.
	if end > len(animes) {
		end = len(animes)
	}

	// Retourne uniquement les animes de la page demandée.
	return animes[start:end], totalPages
}
