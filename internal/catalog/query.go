package catalog

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/adamsih300u/skein/internal/db/dbq"
	"github.com/adamsih300u/skein/internal/media"
)

// SortField is a whitelisted ordering for item listings.
type SortField string

const (
	SortName      SortField = "name"
	SortDateAdded SortField = "dateAdded"
	SortYear      SortField = "year"
	SortIndex     SortField = "index"    // season/episode order
	SortSequence  SortField = "sequence" // a book series' own order; needs BookSeriesID
	SortRandom    SortField = "random"
	SortArtist    SortField = "artist" // albums by artist, books by author
)

// MaxLimit caps one page so a client can't ask for the whole library at once.
const MaxLimit = 1000 // sync tools page by 1000

// Query filters an item listing. Zero values mean "no filter".
type Query struct {
	LibraryID    *uuid.UUID
	ParentID     *uuid.UUID
	SeriesID     *uuid.UUID
	BookSeriesID *uuid.UUID // audiobooks in this series
	PersonID     *uuid.UUID // titles this person is credited in
	CollectionID *uuid.UUID // titles in this collection (ADR 0094)
	TopLevel     bool       // only items with no parent (library root)
	noVideos     bool       // leave out videos libraries (ADR 0032)
	Dirs         []string   // videos directly inside one of these folders
	Kinds        []media.ItemKind
	Search       string // name, plot, genres, tags or cast; with no Sort, best match first
	searchAny    bool   // any word may match, not all (set by Items as a fallback)
	Played       *bool  // the caller's watch state; folders count as played when every episode is
	Favorite     *bool
	Genre        string // music: items tagged with this genre
	TitleGenre   string // movies and shows: titles with this genre (ADR 0093)
	YearFrom     *int32 // inclusive; items without a year never match
	YearTo       *int32 // inclusive
	Sort         SortField
	Desc         bool
	Offset       int
	Limit        int
}

// Page is one page of items plus the total matching count, child counts
// for folders and the caller's own data for each item.
type Page struct {
	Items      []Item
	Total      int
	ChildCount map[uuid.UUID]int64
	UserData   map[uuid.UUID]UserData
	NewCount   map[uuid.UUID]int // Latest only: new items each tile stands for
}

// Items lists the items matching q that the caller can see, in one
// transaction.
func (s *Store) Items(ctx context.Context, q Query) (Page, error) {
	var page Page
	err := s.read(ctx, func(dq *dbq.Queries, tx pgx.Tx) (err error) {
		page, err = items(ctx, dq, tx, q)
		return err
	})
	return page, err
}

func items(ctx context.Context, dq *dbq.Queries, tx pgx.Tx, q Query) (Page, error) {
	where, args, pos := q.where()
	var total int
	if err := tx.QueryRow(ctx, "SELECT count(*) FROM items"+where, args...).Scan(&total); err != nil {
		return Page{}, err
	}
	if total == 0 && pos > 0 && !q.searchAny && len(strings.Fields(q.Search)) > 1 {
		q.searchAny = true // a sentence rarely has every word in one record
		return items(ctx, dq, tx, q)
	}
	limit := q.Limit
	if limit <= 0 || limit > MaxLimit {
		limit = MaxLimit
	}
	sql := fmt.Sprintf("SELECT items.* FROM items%s ORDER BY %s LIMIT %d OFFSET %d",
		where, q.orderBy(pos), limit, max(q.Offset, 0))
	rows, err := tx.Query(ctx, sql, args...)
	if err != nil {
		return Page{}, err
	}
	list, err := pgx.CollectRows(rows, pgx.RowToStructByPos[Item])
	if err != nil {
		return Page{}, err
	}
	counts, err := childCounts(ctx, dq, list)
	if err != nil {
		return Page{}, err
	}
	ud, err := userData(ctx, dq, list)
	return Page{Items: list, Total: total, ChildCount: counts, UserData: ud}, err
}

func childCounts(ctx context.Context, dq *dbq.Queries, items []Item) (map[uuid.UUID]int64, error) {
	var ids []uuid.UUID
	for _, it := range items {
		if !it.Kind.Playable() {
			ids = append(ids, it.ID)
		}
	}
	out := make(map[uuid.UUID]int64, len(ids))
	if len(ids) == 0 {
		return out, nil
	}
	rows, err := dq.CountChildren(ctx, ids)
	for _, r := range rows {
		if r.ParentID != nil {
			out[*r.ParentID] = r.N
		}
	}
	return out, err
}

// where builds the filter. The last result is the 1-based position of the
// search text among the args, or 0 when the query has no search.
func (q Query) where() (string, []any, int) {
	searchPos := 0
	var conds []string
	var args []any
	add := func(cond string, v any) {
		args = append(args, v)
		conds = append(conds, fmt.Sprintf(cond, len(args)))
	}
	conds = append(conds, "version_of IS NULL") // extra file versions show as their lead (ADR 0080)
	if q.LibraryID != nil {
		add("library_id = $%d", *q.LibraryID)
	}
	if q.noVideos {
		conds = append(conds, "library_id NOT IN (SELECT id FROM libraries WHERE kind = 'videos')")
	}
	if q.ParentID != nil {
		add("parent_id = $%d", *q.ParentID)
	}
	if q.SeriesID != nil {
		add("series_id = $%d", *q.SeriesID)
	}
	if q.BookSeriesID != nil {
		add("EXISTS (SELECT 1 FROM book_series_links l WHERE l.book_id = items.id AND l.series_id = $%d)", *q.BookSeriesID)
	}
	if q.PersonID != nil {
		add("EXISTS (SELECT 1 FROM item_credits c WHERE c.item_id = items.id AND c.person_id = $%d)", *q.PersonID)
	}
	if q.CollectionID != nil {
		add("tags @> ARRAY[(SELECT c.tag FROM collections c WHERE c.id = $%d)]", *q.CollectionID)
	}
	if q.TitleGenre != "" {
		add("EXISTS (SELECT 1 FROM item_genres g WHERE g.item_id = items.id AND g.genre = $%d)", q.TitleGenre)
	}
	if q.Dirs != nil {
		add("EXISTS (SELECT 1 FROM unnest($%[1]d::text[]) d WHERE starts_with(path, d || '/') AND strpos(substr(path, length(d) + 2), '/') = 0)", q.Dirs)
	}
	if q.TopLevel {
		conds = append(conds, "parent_id IS NULL")
	}
	if len(q.Kinds) == 1 { // plain equality lets the planner use the (kind, ...) indexes
		add("kind = $%d", string(q.Kinds[0]))
	} else if len(q.Kinds) > 1 {
		kinds := make([]string, len(q.Kinds))
		for i, k := range q.Kinds {
			kinds[i] = string(k)
		}
		add("kind = ANY($%d)", kinds)
	}
	if s := strings.TrimSpace(q.Search); s != "" {
		// A name fragment still matches; the text index adds the rest.
		args = append(args, s, "%"+escapeLike(s)+"%")
		searchPos = len(args) - 1
		conds = append(conds, fmt.Sprintf("(name ILIKE $%d OR EXISTS (SELECT 1 FROM item_search s WHERE s.item_id = items.id AND s.doc @@ %s))",
			len(args), q.tsquery(searchPos)))
	}
	if q.Genre != "" {
		add("EXISTS (SELECT 1 FROM music_info m WHERE m.item_id = items.id AND $%d = ANY(m.genres))", q.Genre)
	}
	if q.YearFrom != nil {
		add("year >= $%d", *q.YearFrom)
	}
	if q.YearTo != nil {
		add("year <= $%d", *q.YearTo)
	}
	if q.Played != nil {
		conds = append(conds, negate(playedSQL, !*q.Played))
	}
	if q.Favorite != nil {
		conds = append(conds, negate(favoriteSQL, !*q.Favorite))
	}
	if len(conds) == 0 {
		return "", nil, 0
	}
	return " WHERE " + strings.Join(conds, " AND "), args, searchPos
}

// tsquery is the SQL for the search text at $pos.
func (q Query) tsquery(pos int) string {
	if q.searchAny {
		return fmt.Sprintf("skein_query_any($%d)", pos)
	}
	return fmt.Sprintf("skein_query_all($%d)", pos)
}

// relevance puts name matches first, then (for any-word searches) the items
// holding the most search words, then the text rank.
func (q Query) relevance(pos int) string {
	terms := ""
	if q.searchAny {
		terms = fmt.Sprintf("coalesce((SELECT skein_terms_matched(s.doc, $%d) FROM item_search s WHERE s.item_id = items.id), 0) DESC, ", pos)
	}
	return fmt.Sprintf("(name ILIKE $%d) DESC, %scoalesce((SELECT ts_rank_cd(s.doc, %s) FROM item_search s WHERE s.item_id = items.id), 0) DESC, sort_name, id",
		pos+1, terms, q.tsquery(pos))
}

func (q Query) orderBy(searchPos int) string {
	dir := "ASC"
	if q.Desc {
		dir = "DESC"
	}
	if q.Sort == "" && searchPos > 0 {
		return q.relevance(searchPos)
	}
	switch q.Sort {
	case SortDateAdded:
		return "date_added " + dir + ", id"
	case SortYear:
		return "year " + dir + " NULLS LAST, sort_name, id"
	case SortIndex:
		return "parent_index_number " + dir + " NULLS FIRST, index_number " + dir + " NULLS LAST, air_date " + dir + " NULLS LAST, sort_name, id"
	case SortSequence:
		if q.BookSeriesID == nil {
			return "sort_name " + dir + ", id"
		}
		// The id is a parsed uuid, so inlining it is safe.
		return fmt.Sprintf("(SELECT sort_seq FROM book_series_links l WHERE l.book_id = items.id AND l.series_id = '%s') %s NULLS LAST, sort_name, id", *q.BookSeriesID, dir)
	case SortRandom:
		return "random()"
	case SortArtist:
		// Each artist's own releases run oldest first, whichever way the artists go.
		return "(SELECT p.sort_name FROM items p WHERE p.id = items.parent_id) " + dir + " NULLS LAST, parent_id, year NULLS LAST, sort_name, id"
	default:
		return "sort_name " + dir + ", id"
	}
}

func escapeLike(s string) string {
	return strings.NewReplacer(`\`, `\\`, "%", `\%`, "_", `\_`).Replace(s)
}
