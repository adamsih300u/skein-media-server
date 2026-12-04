package tmdb

import (
	"strconv"
	"strings"
)

// FindResult holds the TMDB ids an external id maps to.
type FindResult struct {
	MovieResults []idOnly `json:"movie_results"`
	TVResults    []idOnly `json:"tv_results"`
}

type idOnly struct {
	ID int `json:"id"`
}

// SearchResult is one movie or series match.
type SearchResult struct {
	ID    int
	Title string
	Year  int
}

type searchPage struct {
	Results []struct {
		ID           int    `json:"id"`
		Title        string `json:"title"`
		Name         string `json:"name"`
		ReleaseDate  string `json:"release_date"`
		FirstAirDate string `json:"first_air_date"`
	} `json:"results"`
}

func (p searchPage) results() []SearchResult {
	out := make([]SearchResult, 0, len(p.Results))
	for _, r := range p.Results {
		s := SearchResult{ID: r.ID, Title: r.Title, Year: yearOf(r.ReleaseDate)}
		if s.Title == "" {
			s.Title, s.Year = r.Name, yearOf(r.FirstAirDate)
		}
		out = append(out, s)
	}
	return out
}

func yearOf(date string) int {
	y, _, _ := strings.Cut(date, "-")
	n, _ := strconv.Atoi(y)
	return n
}

// Image is one entry in an images response.
type Image struct {
	FilePath    string  `json:"file_path"`
	Lang        *string `json:"iso_639_1"`
	Width       int     `json:"width"`
	Height      int     `json:"height"`
	VoteAverage float64 `json:"vote_average"`
	VoteCount   int     `json:"vote_count"`
}

// Images is the union of TMDB's image list responses.
type Images struct {
	Posters   []Image `json:"posters"`
	Backdrops []Image `json:"backdrops"`
	Logos     []Image `json:"logos"`
	Stills    []Image `json:"stills"`
}

// ExternalIDs are a series' ids elsewhere.
type ExternalIDs struct {
	TVDBID *int   `json:"tvdb_id"`
	IMDBID string `json:"imdb_id"`
}
