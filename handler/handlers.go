package handler

import (
	"data/api"
	"errors"
	"fmt"
	"html/template"
	"net/http"
	"strconv"
)

// Handler regroupe les éléments nécessaires pour gérer les pages du site.
type Handler struct {
	apiClient *api.Client
	templates *template.Template
}

// NewHandler crée un nouveau gestionnaire de pages.
func NewHandler(apiClient *api.Client) *Handler {
	return &Handler{
		apiClient: apiClient,
	}
}

// LoadTemplates charge tous les fichiers HTML du dossier templates.
func (h *Handler) LoadTemplates() error {
	templates, err := template.ParseGlob("templates/*.html")
	if err != nil {
		return fmt.Errorf("impossible de charger les templates : %w", err)
	}

	h.templates = templates
	return nil
}

// Home affiche la page d'accueil.
func (h *Handler) Home(w http.ResponseWriter, r *http.Request) {
	// Vérifie que le visiteur demande bien la page d'accueil.
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	// Répond avec un message temporaire.
	w.Write([]byte("Bienvenue sur AnimeDex !"))
}

// Details affiche les informations d'un anime.
func (h *Handler) Details(w http.ResponseWriter, r *http.Request) {
	// Récupère l'identifiant présent dans l'URL.
	id := r.PathValue("id")

	// Vérifie que l'identifiant est présent.
	if id == "" {
		http.Error(w, "Identifiant manquant", http.StatusBadRequest)
		return
	}

	// Convertit l'identifiant en entier.
	animeID, err := strconv.Atoi(id)
	if err != nil || animeID <= 0 {
		http.Error(w, "Identifiant invalide", http.StatusBadRequest)
		return
	}

	// Récupère les informations de l'anime depuis l'API MAL.
	anime, err := h.apiClient.Details(animeID)
	if err != nil {
		// Vérifie si l'erreur vient d'un code HTTP retourné par MAL.
		var apiErr *api.APIError

		if errors.As(err, &apiErr) {
			// Si MAL ne trouve pas l'anime, on renvoie une erreur 404.
			if apiErr.StatusCode == http.StatusNotFound {
				http.Error(w, "Anime introuvable", http.StatusNotFound)
				return
			}
		}

		// Pour les autres erreurs, on renvoie une erreur 502.
		http.Error(w, "Impossible de récupérer cet anime", http.StatusBadGateway)
		return
	}

	// Affiche temporairement le titre de l'anime.
	fmt.Fprintln(w, anime.Title)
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
	mux.HandleFunc("GET /anime/{id}", h.Details)
	mux.HandleFunc("/", h.NotFound)
}
