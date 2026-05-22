package store

import (
	"github.com/jackc/pgx/v5/pgxpool"
)

const activeJobSQL = `j.is_active = TRUE AND (j.end_date IS NULL OR j.end_date > NOW())`

type Store struct {
	Pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Store {
	return &Store{Pool: pool}
}

var educationOrdinals = map[string]int{
	"High School":      0,
	"Diploma":          1,
	"Bachelors Degree": 2,
	"Masters Degree":   3,
	"PhD":              4,
}

func educationOrdinal(level string) (int, bool) {
	o, ok := educationOrdinals[level]
	return o, ok
}
