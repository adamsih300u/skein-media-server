package catalog

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/adamsih300u/skein/internal/db/dbq"
)

// Letter is a first letter and where it starts in the name-ordered list.
type Letter struct {
	Letter string // A to Z, or # for a digit or symbol
	Offset int
}

// Letters returns where each first letter starts in the list q selects,
// ordered by name. The offsets match Items with Sort name and no Desc.
func (s *Store) Letters(ctx context.Context, q Query) ([]Letter, error) {
	where, args, _ := q.where()
	sql := fmt.Sprintf(`
		SELECT letter, min(rn) - 1 AS first FROM (
			SELECT row_number() OVER (ORDER BY sort_name, id) AS rn,
			       CASE WHEN upper(left(sort_name, 1)) BETWEEN 'A' AND 'Z'
			            THEN upper(left(sort_name, 1)) ELSE '#' END AS letter
			FROM items%s) t
		GROUP BY letter ORDER BY first`, where)
	var out []Letter
	err := s.read(ctx, func(_ *dbq.Queries, tx pgx.Tx) error {
		rows, err := tx.Query(ctx, sql, args...)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var l Letter
			if err := rows.Scan(&l.Letter, &l.Offset); err != nil {
				return err
			}
			out = append(out, l)
		}
		return rows.Err()
	})
	return out, err
}
