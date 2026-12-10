package tmdb

import (
	"context"
	"net/url"
	"strconv"
	"strings"
)

// PersonMatch is one result of a person search.
type PersonMatch struct {
	ID         int     `json:"id"`
	Name       string  `json:"name"`
	Popularity float64 `json:"popularity"`
	Profile    string  `json:"profile_path"`
}

// Person is a person's page: bio, birth date and photo path.
type Person struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	Bio      string `json:"biography"`
	Birthday string `json:"birthday"`
	Profile  string `json:"profile_path"`
	IMDbID   string `json:"imdb_id"`
}

// BirthYear returns the year of Birthday, or 0 when it is unknown.
func (p Person) BirthYear() int {
	y, _, _ := strings.Cut(p.Birthday, "-")
	n, err := strconv.Atoi(y)
	if err != nil {
		return 0
	}
	return n
}

// SearchPerson searches people by name. Results come most popular first.
func (c *Client) SearchPerson(ctx context.Context, name string) ([]PersonMatch, error) {
	var out struct {
		Results []PersonMatch `json:"results"`
	}
	err := c.get(ctx, "/search/person", url.Values{"query": {name}}, &out)
	return out.Results, err
}

// Person fetches one person by TMDB id, with the bio in lang (for example en-US).
func (c *Client) Person(ctx context.Context, id int, lang string) (Person, error) {
	var out Person
	q := url.Values{}
	if lang != "" {
		q.Set("language", lang)
	}
	err := c.get(ctx, "/person/"+strconv.Itoa(id), q, &out)
	return out, err
}
