package store

import (
	"context"

	"github.com/pgvector/pgvector-go"
)

type StandardTitle struct {
	ID    int
	Title string
}

func (s *Store) SearchTitlesFuzzy(ctx context.Context, q string) ([]StandardTitle, error) {
	rows, err := s.Pool.Query(ctx,
		`SELECT id, title FROM standard_job_titles
		 WHERE title % $1
		 ORDER BY title <-> $1
		 LIMIT 5`,
		q,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []StandardTitle
	for rows.Next() {
		var t StandardTitle
		if err := rows.Scan(&t.ID, &t.Title); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func (s *Store) MatchStandardTitleByVector(ctx context.Context, vec pgvector.Vector) (*int, error) {
	var id int
	err := s.Pool.QueryRow(ctx,
		`SELECT id FROM standard_job_titles ORDER BY title_embedding <=> $1 LIMIT 1`,
		vec,
	).Scan(&id)
	if err != nil {
		return nil, err
	}
	return &id, nil
}
