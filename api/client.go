package api

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// Client représente notre client de communication avec MyAnimeList
type Client struct {
	httpClient *http.Client
	clientID   string
}

// NewClient crée un nouveau client API
func NewClient(clientID string) (*Client, error) {
	// ici je vérifie que le l'ID du client est renseigné
	if clientID == "" {
		return nil, fmt.Errorf("MAL_CLIENT_ID est manquant")
	}

	return &Client{
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
		clientID: clientID,
	}, nil
}

// request effectue une requête HTTP vers l'API MyAnimeList.
func (c *Client) request(url string, result interface{}) error {
	// Crée la requête HTTP GET.
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return fmt.Errorf("erreur lors de la création de la requête : %w", err)
	}

	// Ajoute le Client ID pour authentifier la requête.
	req.Header.Set("X-MAL-CLIENT-ID", c.clientID)

	// Envoie la requête à MyAnimeList.
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("erreur lors de la communication avec MAL : %w", err)
	}
	defer resp.Body.Close()

	// Vérifie le code HTTP retourné par l'API.
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)

		return &APIError{
			StatusCode: resp.StatusCode,
			Message:    strings.TrimSpace(string(body)),
		}
	}

	// Décode la réponse JSON dans la structure demandée.
	if err := json.NewDecoder(resp.Body).Decode(result); err != nil {
		return fmt.Errorf("erreur lors de la lecture du JSON : %w", err)
	}

	return nil
}

const baseURL = "https://api.myanimelist.net/v2"

// Details récupère les informations détaillées d'un anime.
func (c *Client) Details(id int) (*Anime, error) {
	// Vérifie que l'identifiant est valide.
	if id <= 0 {
		return nil, fmt.Errorf("identifiant d'anime invalide : %d", id)
	}

	// Construit l'URL de l'API avec les champs souhaités.
	url := fmt.Sprintf(
		"%s/anime/%d?fields=main_picture,alternative_titles,start_date,synopsis,mean,rank,popularity,media_type,status,num_episodes,source,rating,genres,studios", baseURL,
		id,
	)

	// Prépare la structure qui recevra les données JSON.
	var anime Anime

	// Effectue la requête et décode la réponse.
	if err := c.request(url, &anime); err != nil {
		return nil, err
	}

	return &anime, nil
}

// Ranking récupère les animes du classement général de MAL.
func (c *Client) Ranking() ([]Anime, error) {

	// Construit l'URL pour récupérer les 100 premiers animes.
	url := fmt.Sprintf(
		"%s/anime/ranking?ranking_type=all&limit=100&fields=main_picture,alternative_titles,start_date,synopsis,mean,rank,popularity,media_type,status,num_episodes,source,rating,genres,studios",
		baseURL,
	)

	// Prépare la structure qui recevra la réponse JSON.
	var response listResponse

	// Effectue la requête vers MyAnimeList.
	if err := c.request(url, &response); err != nil {
		return nil, err
	}

	// Prépare une liste pour stocker les animes.
	animes := make([]Anime, 0, len(response.Data))

	// Parcourt les résultats reçus.
	for _, element := range response.Data {
		animes = append(animes, element.Node)
	}

	return animes, nil
}

// Season récupère les animes d'une saison (winter, spring, summer ou fall),
// triés par note décroissante.
func (c *Client) Season(year int, season string) ([]Anime, error) {

	// Construit l'URL pour récupérer les 100 meilleurs animes de la saison.
	url := fmt.Sprintf(
		"%s/anime/season/%d/%s?sort=anime_score&limit=100&fields=main_picture,alternative_titles,start_date,synopsis,mean,rank,popularity,media_type,status,num_episodes,source,rating,genres,studios",
		baseURL,
		year,
		season,
	)

	// Prépare la structure qui recevra la réponse JSON.
	var response listResponse

	// Effectue la requête vers MyAnimeList.
	if err := c.request(url, &response); err != nil {
		return nil, err
	}

	// Prépare une liste pour stocker les animes.
	animes := make([]Anime, 0, len(response.Data))

	// Parcourt les résultats reçus.
	for _, element := range response.Data {
		animes = append(animes, element.Node)
	}

	return animes, nil
}

// APIError représente une erreur retournée par MyAnimeList.
type APIError struct {
	StatusCode int
	Message    string
}

// Error retourne le message de l'erreur.
func (e *APIError) Error() string {
	return fmt.Sprintf("MAL a retourné le statut %d : %s", e.StatusCode, e.Message)
}
