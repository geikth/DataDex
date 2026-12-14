package handler

import (
	"data/api"
	"errors"
	"fmt"
	"html/template"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
)

// Handler regroupe les éléments nécessaires pour gérer les pages du site.
type Handler struct {
	apiClient   *api.Client
	templates   map[string]*template.Template
	favorites   map[int]bool
	favoritesMu sync.RWMutex
}

// PageData contient les informations communes à toutes les pages.
type PageData struct {
	Title string
	Data  interface{}
}

// ErrorData contient les informations nécessaires à une page d'erreur.
type ErrorData struct {
	Code    int
	Message string
}

// DetailData contient les informations nécessaires à la page de détails.
type DetailData struct {
	Anime      api.Anime
	IsFavorite bool
	CurrentURL string
}

// SelectOption représente une option dans un menu déroulant.
type SelectOption struct {
	Value string
	Label string
}

// ListData contient les informations nécessaires à une liste d'animes.
type ListData struct {
	BasePath       string
	Query          string
	Genres         []string
	Genre          string
	MediaTypes     []SelectOption
	MediaType      string
	Statuses       []SelectOption
	Status         string
	PerPageOptions []int
	PerPage        int
	ResetURL       string
	Total          int
	TotalPages     int
	Page           int
	Items          []api.Anime
	Favorites      map[int]bool
	CurrentURL     string
	Prev           int
	Next           int
	Pages          []int
}

// PageURL construit l'URL d'une page de résultats.
func (d ListData) PageURL(page int) string {

	// Prépare les paramètres de l'URL.
	params := url.Values{}

	// Conserve les filtres sélectionnés.
	if d.Genre != "" {
		params.Set("genre", d.Genre)
	}

	if d.MediaType != "" {
		params.Set("type", d.MediaType)
	}

	if d.Status != "" {
		params.Set("status", d.Status)
	}

	// Conserve le nombre d'animes par page.
	params.Set("per_page", strconv.Itoa(d.PerPage))

	// Ajoute le numéro de la page demandée.
	params.Set("page", strconv.Itoa(page))

	// Construit l'URL complète.
	return d.BasePath + "?" + params.Encode()
}

// NewHandler crée un nouveau gestionnaire de pages.
func NewHandler(apiClient *api.Client) *Handler {
	h := &Handler{
		apiClient: apiClient,
		favorites: make(map[int]bool),
	}

	// Charge les favoris enregistrés dans le fichier JSON.
	favoris, err := LoadFavorites()
	if err != nil {
		fmt.Printf("Erreur lors du chargement des favoris : %v\n", err)
		return h
	}

	// Transforme la liste des identifiants en map.
	for _, id := range favoris {
		h.favorites[id] = true
	}

	return h
}

// LoadTemplates charge les fichiers HTML séparément pour chaque page.
func (h *Handler) LoadTemplates() error {

	// Les fonctions utilisées directement dans les fichiers HTML.
	fonctions := template.FuncMap{
		"upper": strings.ToUpper,

		// Traduit les statuts renvoyés par MyAnimeList.
		"status": func(statut string) string {
			switch statut {
			case "finished_airing":
				return "Terminé"
			case "currently_airing":
				return "En cours"
			case "not_yet_aired":
				return "À venir"
			default:
				return statut
			}
		},
	}

	// Initialise la map qui contiendra les templates.
	h.templates = make(map[string]*template.Template)

	// Liste des pages du site.
	pages := []string{
		"home",
		"collection",
		"detail",
		"favorites",
		"error",
		"search",
		"season",
	}

	// Charge chaque page indépendamment.
	for _, page := range pages {

		// Chaque page utilise le layout commun.
		fichiers := []string{
			"templates/layout.html",
			"templates/" + page + ".html",
		}

		// Les pages collection et recherche utilisent aussi list.html.
		if page == "collection" || page == "search" {
			fichiers = append(fichiers, "templates/list.html")
		}

		// Analyse les fichiers HTML.
		tmpl, err := template.New("layout").Funcs(fonctions).ParseFiles(fichiers...)
		if err != nil {
			return fmt.Errorf("impossible de charger le template %s : %w", page, err)
		}

		// Enregistre le template dans la map.
		h.templates[page] = tmpl
	}

	return nil
}

// Render affiche le template demandé avec les données fournies.
func (h *Handler) Render(w http.ResponseWriter, page string, data PageData) {

	// Vérifie que le template demandé existe.
	tmpl, existe := h.templates[page]
	if !existe {
		http.Error(w, "Page introuvable", http.StatusInternalServerError)
		return
	}

	// Définit le type de contenu envoyé au navigateur.
	w.Header().Set("Content-Type", "text/html; charset=utf-8")

	// Exécute le template layout avec les données.
	err := tmpl.ExecuteTemplate(w, "layout", data)
	if err != nil {
		http.Error(w, "Erreur lors de l'affichage de la page", http.StatusInternalServerError)
		return
	}
}

// ShowError affiche une page d'erreur HTML.
func (h *Handler) ShowError(w http.ResponseWriter, code int, message string) {

	// Prépare les informations de la page.
	data := PageData{
		Title: "Erreur",
		Data: ErrorData{
			Code:    code,
			Message: message,
		},
	}

	// Définit le code HTTP de la réponse.
	w.WriteHeader(code)

	// Affiche le template error.html.
	h.Render(w, "error", data)
}

// Home affiche la page d'accueil.
func (h *Handler) Home(w http.ResponseWriter, r *http.Request) {

	// Récupère les animes du classement général depuis MAL.
	animes, err := h.apiClient.Ranking()
	if err != nil {
		h.ShowError(
			w,
			http.StatusBadGateway,
			"Impossible de récupérer les animes depuis MyAnimeList",
		)
		return
	}

	// Prépare les données nécessaires à la page.
	data := PageData{
		Title: "Accueil",
		Data: struct {
			Top []api.Anime
		}{
			Top: animes,
		},
	}

	// Affiche le template home.html.
	h.Render(w, "home", data)
}

// Collection affiche la liste des animes.
func (h *Handler) Collection(w http.ResponseWriter, r *http.Request) {

	// Récupère les animes du classement général depuis MAL.
	animes, err := h.apiClient.Ranking()
	if err != nil {
		h.ShowError(
			w,
			http.StatusBadGateway,
			"Impossible de récupérer la collection depuis MyAnimeList",
		)
		return
	}

	// Récupère les choix envoyés par le formulaire.
	genre := r.URL.Query().Get("genre")
	mediaType := r.URL.Query().Get("type")
	status := r.URL.Query().Get("status")

	// Prépare les listes complètes pour les menus déroulants.
	genresDisponibles := GetAvailableGenres(animes)
	typesDisponibles := GetAvailableTypes(animes)
	statutsDisponibles := GetAvailableStatuses(animes)

	// Applique les trois filtres successivement.
	animesFiltres := FilterByGenre(animes, genre)
	animesFiltres = FilterByType(animesFiltres, mediaType)
	animesFiltres = FilterByStatus(animesFiltres, status)

	// Définit les nombres de résultats disponibles par page.
	perPageOptions := []int{10, 20, 50, 100}
	perPage := 20

	// Récupère le nombre de résultats demandé.
	if valeur := r.URL.Query().Get("per_page"); valeur != "" {
		if nombre, err := strconv.Atoi(valeur); err == nil {
			for _, option := range perPageOptions {
				if nombre == option {
					perPage = nombre
					break
				}
			}
		}
	}

	// Récupère le numéro de page demandé.
	page := 1
	if valeur := r.URL.Query().Get("page"); valeur != "" {
		if nombre, err := strconv.Atoi(valeur); err == nil && nombre > 0 {
			page = nombre
		}
	}

	// Calcule le nombre total de résultats et de pages.
	total := len(animesFiltres)
	totalPages := (total + perPage - 1) / perPage

	// Évite de demander une page inexistante.
	if totalPages > 0 && page > totalPages {
		page = totalPages
	}

	// Découpe les résultats pour afficher uniquement la page demandée.
	animesPage, _ := Paginate(animesFiltres, page, perPage)

	// Prépare la liste des numéros de pages.
	var pages []int
	for i := 1; i <= totalPages; i++ {
		pages = append(pages, i)
	}

	// Prépare les numéros des pages précédente et suivante.
	prev := 0
	next := 0

	if page > 1 {
		prev = page - 1
	}

	if page < totalPages {
		next = page + 1
	}

	// Prépare les données nécessaires au template list.html.
	dataListe := ListData{
		BasePath:       "/anime",
		Genres:         genresDisponibles,
		Genre:          genre,
		MediaTypes:     typesDisponibles,
		MediaType:      mediaType,
		Statuses:       statutsDisponibles,
		Status:         status,
		PerPageOptions: perPageOptions,
		PerPage:        perPage,
		ResetURL:       "/anime",
		Total:          total,
		TotalPages:     totalPages,
		Page:           page,
		Items:          animesPage,
		Favorites:      h.favoritesSnapshot(),
		CurrentURL:     r.URL.RequestURI(),
		Prev:           prev,
		Next:           next,
		Pages:          pages,
	}

	// Prépare les données générales de la page.
	data := PageData{
		Title: "Collection",
		Data:  dataListe,
	}

	// Affiche collection.html.
	h.Render(w, "collection", data)
}

// Details affiche les informations d'un anime.
func (h *Handler) Details(w http.ResponseWriter, r *http.Request) {

	// Récupère l'identifiant présent dans l'URL.
	id := r.PathValue("id")

	// Vérifie que l'identifiant est présent.
	if id == "" {
		h.ShowError(w, http.StatusBadRequest, "Identifiant manquant")
		return
	}

	// Convertit l'identifiant en entier.
	animeID, err := strconv.Atoi(id)
	if err != nil || animeID <= 0 {
		h.ShowError(w, http.StatusBadRequest, "Identifiant invalide")
		return
	}

	// Récupère les informations de l'anime depuis l'API MAL.
	anime, err := h.apiClient.Details(animeID)
	if err != nil {

		// Vérifie si l'erreur vient d'un code HTTP retourné par MAL.
		var apiErr *api.APIError

		if errors.As(err, &apiErr) {
			if apiErr.StatusCode == http.StatusNotFound {
				h.ShowError(w, http.StatusNotFound, "Anime introuvable")
				return
			}
		}

		// Pour les autres erreurs, on renvoie une erreur 502.
		h.ShowError(w, http.StatusBadGateway, "Impossible de récupérer cet anime")
		return
	}

	// Prépare les données nécessaires à la page de détails.
	data := PageData{
		Title: anime.Title,
		Data: DetailData{
			Anime:      *anime,
			IsFavorite: h.favoritesSnapshot()[anime.ID],
			CurrentURL: r.URL.RequestURI(),
		},
	}

	// Affiche le template detail.html.
	h.Render(w, "detail", data)
}

// NotFound affiche une erreur lorsque la page demandée n'existe pas.
func (h *Handler) NotFound(w http.ResponseWriter, r *http.Request) {
	http.Error(w, "Page introuvable", http.StatusNotFound)
}

// ServerError affiche une erreur lorsqu'un problème survient sur le serveur.
func (h *Handler) ServerError(w http.ResponseWriter, r *http.Request) {
	http.Error(w, "Une erreur interne est survenue", http.StatusInternalServerError)
}

// RegisterRoutes enregistre les routes du site.
func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /{$}", h.Home)
	mux.HandleFunc("GET /anime", h.Collection)
	mux.HandleFunc("GET /search", h.Search)
	mux.HandleFunc("GET /anime/{id}", h.Details)
	mux.HandleFunc("GET /favorites", h.Favorites)
	mux.HandleFunc("GET /season", h.Season)

	// Routes pour gérer les favoris.
	mux.HandleFunc("POST /favorites/add", h.AddFavorite)
	mux.HandleFunc("POST /favorites/remove", h.RemoveFavorite)

	mux.HandleFunc("/", h.NotFound)
}
