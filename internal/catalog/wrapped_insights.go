package catalog

import (
	"context"
	"time"

	"github.com/adamsih300u/skein/internal/db/dbq"
	"github.com/adamsih300u/skein/internal/insights"
)

// wrappedInsights loads the period's facts and lets the rules speak.
func wrappedInsights(ctx context.Context, q *dbq.Queries, year int, loc *time.Location, since, until time.Time) ([]insights.Insight, error) {
	facts, err := q.WrappedFacts(ctx, dbq.WrappedFactsParams{Since: since, Until: until})
	if err != nil {
		return nil, err
	}
	in := insights.Input{Year: year, Plays: make([]insights.Play, len(facts))}
	for i, f := range facts {
		in.Plays[i] = insights.Play{
			Kind: f.Kind, ItemID: f.ItemID, Name: f.Name, ArtID: f.ArtID,
			RootID: f.RootID, RootName: f.RootName, At: f.PlayedAt.In(loc), Released: int(f.Released),
			Genres: f.Genres, ContentRating: f.ContentRating, Score: f.Score,
		}
	}
	stars, err := q.WrappedStars(ctx, dbq.WrappedStarsParams{Since: since, Until: until})
	if err != nil {
		return nil, err
	}
	for _, s := range stars {
		in.Stars = append(in.Stars, insights.Star{Name: s.Name, Titles: int(s.Titles)})
	}
	return insights.Build(in), nil
}
