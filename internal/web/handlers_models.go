package web

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// modelsFileHandler serves model files from the configured model root. The
// browser fetches ONNX graphs, voice packs and tokenizer files directly; the
// model files never have to be embedded in the binary.
func (s *Server) modelsFileHandler(w http.ResponseWriter, r *http.Request) {
	rel := strings.TrimPrefix(r.URL.Path, "/models/")
	rel = filepath.FromSlash(rel)
	clean := filepath.Clean(rel)
	if clean == "." || clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) {
		http.NotFound(w, r)
		return
	}
	root := s.modelPath()
	full := filepath.Join(root, clean)
	if !withinRoot(root, full) {
		http.NotFound(w, r)
		return
	}
	if fi, err := os.Stat(full); err != nil || fi.IsDir() {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Cache-Control", "public, max-age=3600")
	http.ServeFile(w, r, full)
}

func withinRoot(root, full string) bool {
	rel, err := filepath.Rel(root, full)
	if err != nil {
		return false
	}
	return rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}
