package tagger

import "bookbooru/internal/shared/worker"

// LoadCatalog is the workers' catalogs; neither bookbooru nor a worker
// fetches their URLs.
func LoadCatalog() []worker.CatalogEntry { return CurrentPool().Catalog() }
