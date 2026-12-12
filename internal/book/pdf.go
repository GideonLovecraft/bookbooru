package book

// readPDF intentionally extracts no metadata. A pure-Go PDF parser would add
// significant weight for little gain: the filename and sidecar carry title,
// author and source, and the browser renders the document itself.
func readPDF(string) (Result, error) {
	return Result{}, nil
}
