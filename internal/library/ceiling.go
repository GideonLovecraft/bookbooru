package library

import (
	"sync"

	"bookbooru/internal/db"
	"bookbooru/internal/gallery"
	"bookbooru/internal/search"
	"bookbooru/internal/shared/contract"
)

// Ceiling is shared by one request's goroutines; mu guards the lazy cache.
type Ceiling struct {
	level string
	cx    *Gallery

	mu             sync.Mutex
	excludedIDs    []int64
	excludedLoaded bool
}

// Level is the raw cookie value; "explicit" means no ceiling too, so gate
// on IsActive.
func (c *Ceiling) Level() string {
	if c == nil {
		return ""
	}
	return c.level
}

func (c *Ceiling) IsActive() bool {
	if c == nil {
		return false
	}
	return c.level != "" && c.level != "explicit"
}

func (c *Ceiling) Apply(userExpr search.Expr) search.Expr {
	return search.ApplyCeiling(userExpr, c.Level())
}

func (c *Ceiling) ExcludedTagIDs() []int64 {
	if c == nil {
		return nil
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.excludedLoaded {
		return c.excludedIDs
	}
	if !c.IsActive() {
		return nil
	}
	c.excludedLoaded = true
	if c.cx == nil || c.cx.TagSvc == nil {
		return nil
	}
	c.excludedIDs = c.cx.TagSvc.RatingTagIDsAbove(c.level)
	return c.excludedIDs
}

func notExistsRatingPredicate(col, in string) string {
	return `NOT EXISTS (SELECT 1 FROM image_tags it WHERE it.image_id = ` + col + ` AND it.tag_id IN (` + in + `))`
}

// Empty when inactive, so the caller can omit the WHERE and keep the
// covering scan.
func (c *Ceiling) WhereOne(col string) (string, []any) {
	ids := c.ExcludedTagIDs()
	if len(ids) == 0 {
		return "", nil
	}
	in, args := db.InPlaceholders(ids)
	return notExistsRatingPredicate(col, in), args
}

// Rows pass with rank_col <= rank, so the unrated -1 passes every level.
func (c *Ceiling) RankCeiling() (int, bool) {
	if c == nil || !c.IsActive() {
		return 0, false
	}
	return contract.RatingRank(c.level), true
}

func (c *Ceiling) RankFilter() gallery.RankCeiling {
	rank, active := c.RankCeiling()
	return gallery.RankCeiling{Rank: rank, Active: active}
}

// g may be nil: Apply still works and ExcludedTagIDs returns nil.
func NewCeiling(level string, g *Gallery) *Ceiling {
	return &Ceiling{level: level, cx: g}
}
