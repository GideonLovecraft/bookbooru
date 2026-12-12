package search

import (
	"bookbooru/internal/counts"
	"bookbooru/internal/db"
	"bookbooru/internal/relations"
)

type Source struct {
	DB              *db.DB
	Tree            *relations.BKTree
	Tallies         *counts.Tallies
	Cache           *AdjacencyCache
	LookupBackends  []string
	heldTalliesOnly bool
}
