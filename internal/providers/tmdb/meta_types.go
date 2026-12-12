package tmdb

import "sync"

// certRegion is whose content ratings Skein shows (PG-13, TV-MA...).
const certRegion = "US"

type named struct {
	Name string `json:"name"`
}

// detail is the part of a movie or series response Skein reads. The
// release and content rating lists arrive through append_to_response.
type detail struct {
	Overview     string  `json:"overview"`
	Tagline      string  `json:"tagline"`
	Genres       []named `json:"genres"`
	Companies    []named `json:"production_companies"`
	Networks     []named `json:"networks"`
	VoteAverage  float64 `json:"vote_average"`
	VoteCount    int     `json:"vote_count"`
	ReleaseDate  string  `json:"release_date"`
	FirstAirDate string  `json:"first_air_date"`
	Credits      struct {
		Cast []cast `json:"cast"`
	} `json:"credits"`
	ReleaseDates struct {
		Results []struct {
			Region string `json:"iso_3166_1"`
			Dates  []struct {
				Certification string `json:"certification"`
			} `json:"release_dates"`
		} `json:"results"`
	} `json:"release_dates"`
	ContentRatings struct {
		Results []struct {
			Region string `json:"iso_3166_1"`
			Rating string `json:"rating"`
		} `json:"results"`
	} `json:"content_ratings"`
}

// season lists a season's episodes, one call for the whole season.
type season struct {
	Episodes []episode `json:"episodes"`
}

type episode struct {
	Number      int     `json:"episode_number"`
	Overview    string  `json:"overview"`
	VoteAverage float64 `json:"vote_average"`
	VoteCount   int     `json:"vote_count"`
	AirDate     string  `json:"air_date"`
	GuestStars  []cast  `json:"guest_stars"`
}

// cast is one credited actor in a TMDB response.
type cast struct {
	ID        int    `json:"id"`
	Name      string `json:"name"`
	Character string `json:"character"`
}

// seasonCache keeps recent season responses, so a season's episodes cost
// one request between them. It empties itself when full.
type seasonCache struct {
	mu sync.Mutex
	m  map[string]season
}

const seasonCacheMax = 128

func (c *seasonCache) get(key string) (season, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	s, ok := c.m[key]
	return s, ok
}

func (c *seasonCache) put(key string, s season) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.m == nil || len(c.m) >= seasonCacheMax {
		c.m = map[string]season{}
	}
	c.m[key] = s
}
