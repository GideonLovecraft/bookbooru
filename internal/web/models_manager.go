package web

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type modelFileSpec struct {
	Rel  string `json:"rel"`
	URL  string `json:"url"`
	Size int64  `json:"size"`
}

type modelSpec struct {
	ID      string          `json:"id"`
	Name    string          `json:"name"`
	Kind    string          `json:"kind"`
	Lang    string          `json:"lang"`
	Note    string          `json:"note"`
	Root    string          `json:"root"`
	Files   []modelFileSpec `json:"-"`
	Total   int64           `json:"total"`
	Removal string          `json:"-"`
}

var (
	kokoroENBase = "https://huggingface.co/onnx-community/Kokoro-82M-v1.0-ONNX/resolve/main/"
	kokoroRUBase = "https://huggingface.co/zaakirio/kokoro-ru/resolve/main/"
	ocrBase      = "https://huggingface.co/snowfluke/ppu-paddle-ocr-models/resolve/main/"
)

func modelSpecs() []modelSpec {
	enFiles := []modelFileSpec{
		{"config.json", kokoroENBase + "config.json", 0},
		{"tokenizer.json", kokoroENBase + "tokenizer.json", 0},
		{"tokenizer_config.json", kokoroENBase + "tokenizer_config.json", 0},
		{"onnx/model.onnx", kokoroENBase + "onnx/model.onnx", 325634452},
	}
	var voices []modelFileSpec
	for _, v := range strings.Fields("af_heart af_bella af_nicole af_alloy af_aoede af_jessica af_kore af_nova af_river af_sarah af_sky am_adam am_echo am_eric am_fenrir am_liam am_michael am_onyx am_puck am_santa bf_alice bf_emma bf_isabella bf_lily bm_daniel bm_fable bm_george bm_lewis") {
		voices = append(voices, modelFileSpec{"voices/" + v + ".bin", kokoroENBase + "voices/" + v + ".bin", 522240})
	}
	ruFiles := []modelFileSpec{
		{"config.json", kokoroRUBase + "config.json", 0},
		{"tokenizer.json", kokoroRUBase + "tokenizer.json", 0},
		{"tokenizer_config.json", kokoroRUBase + "tokenizer_config.json", 0},
		{"onnx/model.onnx", kokoroRUBase + "onnx/model.onnx", 325634452},
		{"onnx/model_dima.onnx", kokoroRUBase + "onnx/model_dima.onnx", 325634452},
		{"voices/sveta.bin", kokoroRUBase + "voices/sveta.bin", 0},
		{"voices/masha.bin", kokoroRUBase + "voices/masha.bin", 0},
		{"voices/dima.bin", kokoroRUBase + "voices/dima.bin", 0},
	}
	ocrDet := modelFileSpec{"detection/PP-OCRv5_mobile_det_infer.onnx", ocrBase + "detection/PP-OCRv5_mobile_det_infer.onnx", 4748769}
	ocrEN := []modelFileSpec{
		ocrDet,
		{"recognition/en_PP-OCRv5_mobile_rec_infer.onnx", ocrBase + "recognition/multi/en/v5/en_PP-OCRv5_mobile_rec_infer.onnx", 7962368},
		{"recognition/en_dict.txt", ocrBase + "recognition/multi/en/v5/ppocrv5_en_dict.txt", 1417},
	}
	ocrRU := []modelFileSpec{
		ocrDet,
		{"recognition/cyrillic_PP-OCRv5_mobile_rec_infer.onnx", ocrBase + "recognition/multi/cyrillic/v5/cyrillic_PP-OCRv5_mobile_rec_infer.onnx", 8073294},
		{"recognition/cyrillic_dict.txt", ocrBase + "recognition/multi/cyrillic/v5/ppocrv5_cyrillic_dict.txt", 2782},
	}
	ocrLayout := []modelFileSpec{
		{"layout/PP-DocLayoutV3.onnx", ocrBase + "layout/PP-DocLayoutV3.onnx", 136314880},
		{"layout/PP-LCNet_x1_0_doc_ori.onnx", ocrBase + "correction/PP-LCNet_x1_0_doc_ori.onnx", 7340032},
		{"layout/PP-LCNet_x0_25_textline_ori.onnx", ocrBase + "correction/PP-LCNet_x0_25_textline_ori.onnx", 1048576},
	}
	out := []modelSpec{
		{ID: "kokoro-en", Name: "Kokoro 82M English", Kind: "tts", Lang: "en", Note: "fp32 WebGPU · 28 voices", Root: "kokoro-en", Files: enFiles, Removal: "kokoro-en"},
		{ID: "kokoro-en-voices", Name: "Kokoro English voices", Kind: "tts", Lang: "en", Note: "28 local voice packs", Root: "kokoro-en", Files: voices, Removal: "kokoro-en/voices"},
		{ID: "kokoro-ru", Name: "Kokoro-ru", Kind: "tts", Lang: "ru", Note: "fp32 WebGPU · sveta/masha/dima", Root: "kokoro-ru", Files: ruFiles, Removal: "kokoro-ru"},
		{ID: "ocr-en", Name: "PaddleOCR English", Kind: "ocr", Lang: "en", Note: "PP-OCRv5 mobile", Root: "ocr-en", Files: ocrEN, Removal: "ocr-en"},
		{ID: "ocr-ru", Name: "PaddleOCR Russian", Kind: "ocr", Lang: "ru", Note: "PP-OCRv5 Cyrillic mobile", Root: "ocr-ru", Files: ocrRU, Removal: "ocr-ru"},
		{ID: "ocr-layout", Name: "PaddleOCR document layout", Kind: "ocr", Lang: "any", Note: "PP-DocLayout · paragraphs/reading order", Root: "ocr-layout", Files: ocrLayout, Removal: "ocr-layout"},
	}
	for i := range out {
		for _, f := range out[i].Files {
			out[i].Total += f.Size
		}
	}
	return out
}

var (
	modelJobsMu sync.Mutex
	modelJobs   = map[string]*modelJob{}
)

type modelJob struct {
	Status     string `json:"status"`
	Downloaded int64  `json:"downloaded"`
	Total      int64  `json:"total"`
	Error      string `json:"error,omitempty"`
}

func (s *Server) modelRoot() string {
	cfg := s.cfgSnapshot()
	root := cfg.Paths.ModelPath
	if root == "" {
		root = filepath.Join(cfg.Paths.DataPath, "models")
	}
	_ = os.MkdirAll(root, 0o755)
	return root
}

func (s *Server) modelStatus(w http.ResponseWriter, r *http.Request) {
	root := s.modelRoot()
	rows := []map[string]any{}
	for _, spec := range modelSpecs() {
		var have int64
		installed := true
		for _, f := range spec.Files {
			st, err := os.Stat(filepath.Join(root, spec.Root, filepath.FromSlash(f.Rel)))
			if err == nil {
				have += st.Size()
			} else {
				installed = false
			}
		}
		modelJobsMu.Lock()
		job := modelJobs[spec.ID]
		modelJobsMu.Unlock()
		rows = append(rows, map[string]any{
			"id": spec.ID, "name": spec.Name, "kind": spec.Kind, "lang": spec.Lang,
			"note": spec.Note, "installed": installed, "bytes": have, "total": spec.Total,
			"job": job,
		})
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(rows)
}

func (s *Server) modelDownload(w http.ResponseWriter, r *http.Request) {
	var body struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	var spec *modelSpec
	for _, m := range modelSpecs() {
		if m.ID == body.ID {
			copy := m
			spec = &copy
			break
		}
	}
	if spec == nil {
		http.Error(w, "unknown model", http.StatusNotFound)
		return
	}
	modelJobsMu.Lock()
	if j := modelJobs[spec.ID]; j != nil && j.Status == "running" {
		modelJobsMu.Unlock()
		http.Error(w, "already running", http.StatusConflict)
		return
	}
	modelJobs[spec.ID] = &modelJob{Status: "running", Total: spec.Total}
	modelJobsMu.Unlock()
	go s.runModelDownload(*spec)
	w.WriteHeader(http.StatusAccepted)
}

func (s *Server) runModelDownload(spec modelSpec) {
	root := s.modelRoot()
	fail := func(err error) {
		modelJobsMu.Lock()
		modelJobs[spec.ID] = &modelJob{Status: "error", Error: err.Error()}
		modelJobsMu.Unlock()
	}
	var done int64
	for _, f := range spec.Files {
		path := filepath.Join(root, spec.Root, filepath.FromSlash(f.Rel))
		if st, err := os.Stat(path); err == nil && st.Size() > 0 {
			done += st.Size()
			modelJobsMu.Lock()
			modelJobs[spec.ID].Downloaded = done
			modelJobsMu.Unlock()
			continue
		}
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			fail(err)
			return
		}
		if err := downloadModelFile(f.URL, path, func(n int64) {
			modelJobsMu.Lock()
			modelJobs[spec.ID].Downloaded = done + n
			modelJobsMu.Unlock()
		}); err != nil {
			fail(err)
			return
		}
		done += f.Size
		modelJobsMu.Lock()
		modelJobs[spec.ID].Downloaded = done
		modelJobsMu.Unlock()
	}
	modelJobsMu.Lock()
	modelJobs[spec.ID] = &modelJob{Status: "done", Downloaded: done, Total: spec.Total}
	modelJobsMu.Unlock()
}

func downloadModelFile(url, path string, progress func(int64)) error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("%s: %s", url, resp.Status)
	}
	tmp := path + ".part"
	out, err := os.Create(tmp)
	if err != nil {
		return err
	}
	defer out.Close()
	buf := make([]byte, 256*1024)
	var n int64
	for {
		r, er := resp.Body.Read(buf)
		if r > 0 {
			if _, ew := out.Write(buf[:r]); ew != nil {
				return ew
			}
			n += int64(r)
			progress(n)
		}
		if er == io.EOF {
			break
		}
		if er != nil {
			return er
		}
	}
	if err := out.Close(); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func (s *Server) modelRemove(w http.ResponseWriter, r *http.Request) {
	var body struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	var spec *modelSpec
	for _, m := range modelSpecs() {
		if m.ID == body.ID {
			copy := m
			spec = &copy
			break
		}
	}
	if spec == nil {
		http.Error(w, "unknown model", http.StatusNotFound)
		return
	}
	path := filepath.Join(s.modelRoot(), filepath.FromSlash(spec.Removal))
	if err := os.RemoveAll(path); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
