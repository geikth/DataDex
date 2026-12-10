package api

// Anime représente un anime renvoyé par l'API
type Anime struct {
	ID                int      `json:"id"`
	Title             string   `json:"title"`
	MainPicture       Picture  `json:"main_picture"`
	AlternativeTitles AltTitle `json:"alternative_titles"`
	StartDate         string   `json:"start_date"`
	Synopsis          string   `json:"synopsis"`
	Mean              float64  `json:"mean"`
	Rank              int      `json:"rank"`
	Popularity        int      `json:"popularity"`
	MediaType         string   `json:"media_type"`
	Status            string   `json:"status"`
	NumEpisodes       int      `json:"num_episodes"`
	Source            string   `json:"source"`
	Rating            string   `json:"rating"`
	Genres            []Genre  `json:"genres"`
	Studios           []Studio `json:"studios"`
}

type Picture struct {
	Medium string `json:"medium"`
	Large  string `json:"large"`
}

type AltTitle struct {
	En string `json:"en"`
	Ja string `json:"ja"`
}

type Genre struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type Studio struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// Chaque anime est contenu dans un objet node
type listResponse struct {
	Data []struct {
		Node Anime `json:"node"`
	} `json:"data"`
}
