package search

import (
	"bookbooru/internal/counts"
	"bookbooru/internal/db"
)

type Source struct {
	DB              *db.DB
	Tallies         *counts.Tallies
	Cache           *AdjacencyCache
	LookupBackends  []string
	heldTalliesOnly bool
}
