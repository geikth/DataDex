# DataDex

## Présentation

DataDex est un site web qui explore des animes à partir de l'API MyAnimeList 

## Fonctionnalités

* Afficher le classement des animes (collection) avec une page de détails pour chacun
* Rechercher un anime par son titre ou son synopsis
* Filtrer la collection par genre, par type et par statut, avec des filtres cumulables
* Paginer les résultats, avec un nombre par page au choix (10, 20, 50 ou 100)
* Consulter les animes d'une saison (hiver, printemps, été, automne) pour une année donnée
* Ajouter et retirer des animes d'une liste de favoris, enregistrée dans un fichier JSON côté serveur
* Afficher des pages d'erreur (400, 404, 502) sans jamais planter, même si l'API est hors ligne

## Technologies

* Go
* HTML et CSS
* API MyAnimeList v2

## Prérequis

* Un Client ID MyAnimeList  sur `https://myanimelist.net/apiconfig` (Account Settings → API → Create ID)
* Une connexion Internet

## Installation

```
git clone <url-du-depot>
cd DataDex
```

## Lancement

Le site est ensuite disponible sur `http://localhost:8080`. Il faut lancer la commande à la racine du projet, à côté de `main.go`.

## Routes

| Route | Description |
|---|---|
| `GET /` | Page d'accueil |
| `GET /anime` | Collection : filtres `genre`, `type`, `status` et pagination `page`, `per_page` |
| `GET /anime/{id}` | Détails d'un anime |
| `GET /search?q=` | Recherche dans le titre et le synopsis |
| `GET /season?year=&season=` | Animes d'une saison (par défaut, la saison en cours) |
| `GET /favorites` | Liste des favoris |
| `POST /favorites/add` | Ajoute un anime aux favoris (champ `id`) |
| `POST /favorites/remove` | Retire un anime des favoris (champ `id`) |
| `GET /about` | Présentation du projet et retour d'expérience |
| `GET /css/...` | Fichiers CSS |
| toute autre route | Page d'erreur 404 |

## API utilisée

API MyAnimeList v2 : `https://api.myanimelist.net/v2`


| Endpoint | Utilisation |
|---|---|
| `GET /anime/ranking?ranking_type=all&limit=100` | Classement général : accueil, collection et recherche |
| `GET /anime/{id}` | Détails d'un anime : page de détails, favoris |
| `GET /anime/season/{year}/{season}?sort=anime_score&limit=100` | Animes d'une saison, triés par note |

Les paramètres de recherche, de filtre et de pagination de l'API ne sont pas utilisés : tout est fait en Go sur les données récupérées.

## Architecture

```
DataDex/
├── main.go
├── go.mod
├── api/
│   ├── client.go
│   └── models.go
├── handler/
│   ├── handlers.go
│   ├── search.go
│   ├── filters.go
│   ├── pagination.go
│   ├── favorites.go
│   ├── season.go
│   └── about.go
├── templates/
│   ├── layout.html
│   ├── home.html
│   ├── collection.html
│   ├── list.html
│   ├── search.html
│   ├── season.html
│   ├── detail.html
│   ├── favorites.html
│   ├── about.html
│   └── error.html
├── static/
│   └── style.css
├── data/
│   └── favorites.json   (créé automatiquement)
└── README.md
```

Projet réalisé en groupe : Antoine Sanchez et Bryan Foka