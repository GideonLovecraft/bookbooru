package web

import (
	"archive/zip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"bookbooru/internal/book"
	"bookbooru/internal/library"
	"bookbooru/internal/shared/logx"
)

const fanficFareListSep = "␟"

var (
	fanficFareFormats = []string{"epub", "html", "mobi"}
	// FanFicFare flattens list metadata for CLI JSON. A rare separator keeps
	// author/tag lists lossless without relying on the stock ", " join.
	fanficFareListFields = []string{
		"author", "authorId", "authorUrl", "category", "characters", "fandoms",
		"freeformtags", "ao3categories", "warnings", "ships", "relationships",
		"genre", "tags", "extratags", "collections", "sitetags", "additional_tags",
	}
	fanficFareSubjectFields = []string{
		"extratags", "genre", "category", "characters", "ships", "status",
		"fandoms", "freeformtags", "ao3categories", "warnings", "rating", "tags",
	}
	fanficFareSeriesRe = regexp.MustCompile(`^(.*?)\s*\[([^\]]+)\]\s*$`)
)

func fanficFareValidFormat(format string) bool {
	format = strings.ToLower(strings.TrimSpace(format))
	for _, allowed := range fanficFareFormats {
		if format == allowed {
			return true
		}
	}
	return false
}

func fanficFareString(meta map[string]any, key string) string {
	switch value := meta[key].(type) {
	case string:
		return strings.TrimSpace(value)
	case json.Number:
		return value.String()
	case float64:
		return strconv.FormatFloat(value, 'f', -1, 64)
	case bool:
		return strconv.FormatBool(value)
	}
	return ""
}

func fanficFareList(meta map[string]any, key string) []string {
	raw := fanficFareString(meta, key)
	if raw == "" {
		if values, ok := meta[key].([]any); ok {
			var out []string
			for _, value := range values {
				if name := strings.TrimSpace(fmt.Sprint(value)); name != "" {
					out = append(out, name)
				}
			}
			return out
		}
		return nil
	}
	seen := map[string]bool{}
	var out []string
	for _, part := range strings.Split(raw, fanficFareListSep) {
		name := strings.TrimSpace(part)
		if name == "" || seen[strings.ToLower(name)] {
			continue
		}
		seen[strings.ToLower(name)] = true
		out = append(out, name)
	}
	return out
}

func fanficFareInt(meta map[string]any, key string) int {
	raw := fanficFareString(meta, key)
	if raw == "" {
		return 0
	}
	if n, err := strconv.Atoi(raw); err == nil {
		return n
	}
	clean := strings.NewReplacer(",", "", " ", "", "\u00a0", "").Replace(raw)
	n, _ := strconv.Atoi(clean)
	return n
}

func fanficFareTags(meta map[string]any) []book.Tag {
	var tags []book.Tag
	seen := map[string]bool{}
	add := func(category string, fields ...string) {
		for _, field := range fields {
			for _, name := range fanficFareList(meta, field) {
				key := strings.ToLower(strings.TrimSpace(name))
				if key == "" || seen[key] {
					continue
				}
				seen[key] = true
				tags = append(tags, book.Tag{Name: strings.TrimSpace(name), Category: category})
			}
		}
	}
	add("fandom", "fandoms", "category")
	add("genre", "genre")
	add("ao3_category", "ao3categories")
	add("warning", "warnings")
	add("relationship", "ships", "relationships")
	add("character", "characters")
	add("general", "freeformtags", "tags", "extratags", "sitetags", "additional_tags")
	return tags
}

func mapFanficFareMetadata(meta map[string]any, format, runtimeVersion, logRel string) (book.Metadata, error) {
	title := fanficFareString(meta, "title")
	storyID := fanficFareString(meta, "storyId")
	site := fanficFareString(meta, "site")
	siteabbrev := fanficFareString(meta, "siteabbrev")
	if site == "" {
		site = siteabbrev
	}
	if title == "" || storyID == "" || site == "" {
		return book.Metadata{}, errors.New("FanFicFare metadata is missing title, storyId, or site")
	}
	author := strings.Join(fanficFareList(meta, "author"), ", ")
	published := fanficFareString(meta, "datePublished")
	created := fanficFareString(meta, "dateCreated")
	if published == "" {
		published = created
	}
	updated := fanficFareString(meta, "dateUpdated")
	if updated == "" {
		updated = published
	}
	language := fanficFareString(meta, "langcode")
	if language == "" {
		language = ao3LanguageCode(fanficFareString(meta, "language"))
	}
	series := fanficFareString(meta, "series")
	seriesIndex := fanficFareString(meta, "seriesIndex")
	if seriesIndex == "" {
		if m := fanficFareSeriesRe.FindStringSubmatch(series); len(m) == 3 {
			series, seriesIndex = strings.TrimSpace(m[1]), strings.TrimSpace(m[2])
		}
	}
	chapterList, ok := meta["zchapters"].([]any)
	if !ok || len(chapterList) == 0 {
		return book.Metadata{}, errors.New("FanFicFare metadata has no downloaded chapter inventory")
	}
	totalChapters := fanficFareString(meta, "numChapters")
	chapters := strconv.Itoa(len(chapterList))
	if totalChapters != "" && totalChapters != chapters {
		chapters += "/" + totalChapters
	}
	sourceURL := fanficFareString(meta, "storyUrl")
	if sourceURL == "" {
		sourceURL = fanficFareString(meta, "url")
	}
	rawMetadata := make(map[string]any, len(meta))
	for key, value := range meta {
		switch key {
		case "zchapters", "output_css", "output_filename":
			continue
		}
		rawMetadata[key] = value
	}
	return book.Metadata{
		Title: title, Author: author, Type: book.TypeFanfiction,
		Series: series, SeriesIndex: seriesIndex, Language: language,
		Summary:  fanficFareString(meta, "description"),
		Rating:   ao3RatingValue(fanficFareString(meta, "rating")),
		Warnings: strings.Join(fanficFareList(meta, "warnings"), ", "),
		Category: strings.Join(fanficFareList(meta, "category"), ", "),
		Status:   book.NormalizeStatus(fanficFareString(meta, "status")),
		Words:    fanficFareInt(meta, "numWords"),
		Chapters: chapters, Kudos: fanficFareInt(meta, "kudos"),
		Hits: fanficFareInt(meta, "hits"), Bookmarks: fanficFareInt(meta, "bookmarks"),
		Comments: fanficFareInt(meta, "comments"), Published: published, Updated: updated,
		Year: fanficFareYear(published), Source: sourceURL, Tags: fanficFareTags(meta),
		Extra: map[string]any{
			"fanficfare_id": storyID, "fanficfare_site": site, "fanficfare_siteabbrev": siteabbrev,
			"fanficfare_url": sourceURL, "fanficfare_format": format,
			"fanficfare_version": runtimeVersion, "fanficfare_log": logRel,
			"fanficfare_metadata": rawMetadata,
			"downloaded_at":       time.Now().UTC().Format(time.RFC3339Nano),
		},
	}, nil
}

func fanficFareYear(raw string) string {
	raw = strings.TrimSpace(raw)
	if len(raw) < 4 {
		return ""
	}
	for _, r := range raw[:4] {
		if r < '0' || r > '9' {
			return ""
		}
	}
	return raw[:4]
}

type fanficFareExisting struct {
	FileID                                 int64
	Path, WorkUID, EditionUID              string
	Format, Site, SiteAbbrev, StoryID, URL string
}

func (ex fanficFareExisting) sameIdentity(other fanficFareExisting) bool {
	if ex.StoryID == "" || other.StoryID == "" || ex.StoryID != other.StoryID {
		return false
	}
	if ex.SiteAbbrev != "" && other.SiteAbbrev != "" {
		return strings.EqualFold(ex.SiteAbbrev, other.SiteAbbrev)
	}
	return strings.EqualFold(ex.Site, other.Site)
}

func (s *Server) fanficFareExistingRows(cx *library.Gallery) []fanficFareExisting {
	if cx == nil {
		return nil
	}
	rows, err := cx.DB.Read.Query(`SELECT f.id, f.canonical_path, COALESCE(w.uid, ''), COALESCE(e.uid, ''), COALESCE(bm.extra, '')
		FROM book_metadata bm JOIN files f ON f.id = bm.file_id
		LEFT JOIN work_files wf ON wf.file_id = f.id
		LEFT JOIN works w ON w.id = wf.work_id
		LEFT JOIN editions e ON e.id = wf.edition_id
		WHERE bm.extra LIKE '%fanficfare_id%' AND f.is_missing = 0
		ORDER BY f.id DESC`)
	if err != nil {
		return nil
	}
	defer func() { _ = rows.Close() }()
	var out []fanficFareExisting
	for rows.Next() {
		var ex fanficFareExisting
		var rawExtra string
		if rows.Scan(&ex.FileID, &ex.Path, &ex.WorkUID, &ex.EditionUID, &rawExtra) != nil {
			continue
		}
		var extra map[string]any
		if json.Unmarshal([]byte(rawExtra), &extra) != nil {
			continue
		}
		ex.Format = strings.ToLower(extraStringValue(extra, "fanficfare_format"))
		if ex.Format == "" {
			ex.Format = strings.TrimPrefix(strings.ToLower(filepath.Ext(ex.Path)), ".")
		}
		ex.Site = extraStringValue(extra, "fanficfare_site")
		ex.SiteAbbrev = extraStringValue(extra, "fanficfare_siteabbrev")
		ex.StoryID = extraStringValue(extra, "fanficfare_id")
		ex.URL = extraStringValue(extra, "fanficfare_url")
		if ex.StoryID != "" {
			out = append(out, ex)
		}
	}
	return out
}

func (s *Server) findFanficFareExisting(cx *library.Gallery, fileID int64, url, storyID, site, siteAbbrev, format string) *fanficFareExisting {
	want := fanficFareExisting{StoryID: storyID, Site: site, SiteAbbrev: siteAbbrev, URL: url, Format: format}
	for _, ex := range s.fanficFareExistingRows(cx) {
		if format != "" && ex.Format != format {
			continue
		}
		if fileID > 0 {
			if ex.FileID == fileID {
				copy := ex
				return &copy
			}
			continue
		}
		if storyID != "" {
			if ex.sameIdentity(want) {
				copy := ex
				return &copy
			}
			continue
		}
		if url != "" && strings.EqualFold(strings.TrimRight(ex.URL, "/"), strings.TrimRight(url, "/")) {
			copy := ex
			return &copy
		}
	}
	return nil
}

func (s *Server) startFanficFareRedownload(cx *library.Gallery, url, format, title string, fileID int64, cookies, batchID, batchURL string) (bool, error) {
	url = strings.TrimSpace(url)
	if url == "" {
		return false, errors.New("FanFicFare work has no recorded source URL")
	}
	if !fanficFareValidFormat(format) {
		format = "epub"
	}
	return s.queueDownloadRequest(downloadRequest{
		Source: "fanficfare", Slug: url, Title: title, Format: format, FanFicFareURL: url,
		FanFicFareCookies: cookies, FanFicFareProgress: true,
		BatchID: batchID, BatchURL: batchURL,
		Force: true, ExistingFileID: fileID, Gallery: s.activeGallery(), GalleryDir: cx.GalleryPath,
	})
}

func setFanficFareEnv(env []string, key, value string) []string {
	out := env[:0]
	for _, entry := range env {
		name, _, _ := strings.Cut(entry, "=")
		if strings.EqualFold(name, key) {
			continue
		}
		out = append(out, entry)
	}
	return append(out, key+"="+value)
}

func validateFanficFareOutput(file, format string) error {
	info, err := os.Stat(file)
	if err != nil || info.Size() == 0 {
		return fmt.Errorf("FanFicFare did not produce a non-empty %s file", format)
	}
	if format == "epub" {
		z, err := zip.OpenReader(file)
		if err != nil {
			return fmt.Errorf("FanFicFare EPUB is not a valid archive: %w", err)
		}
		defer func() { _ = z.Close() }()
		found := false
		for _, entry := range z.File {
			if entry.Name == "META-INF/container.xml" {
				found = true
				break
			}
		}
		if !found {
			return errors.New("FanFicFare EPUB is missing META-INF/container.xml")
		}
	}
	return nil
}

func normalizeFanficFareRange(beginRaw, endRaw string) (string, string, error) {
	beginRaw, endRaw = strings.TrimSpace(beginRaw), strings.TrimSpace(endRaw)
	check := func(raw string) (int, error) {
		if raw == "" {
			return 0, nil
		}
		n, err := strconv.Atoi(raw)
		if err != nil || n < 1 {
			return 0, errors.New("chapter range must use whole chapter numbers starting at 1")
		}
		return n, nil
	}
	begin, err := check(beginRaw)
	if err != nil {
		return "", "", err
	}
	end, err := check(endRaw)
	if err != nil {
		return "", "", err
	}
	if begin == 0 && end == 0 {
		return "", "", nil
	}
	if begin > 0 && end > 0 && begin > end {
		return "", "", errors.New("ending chapter must be at or after the starting chapter")
	}
	if begin > 0 {
		beginRaw = strconv.Itoa(begin)
	}
	if end > 0 {
		endRaw = strconv.Itoa(end)
	}
	return beginRaw, endRaw, nil
}

func normalizeFanficFareCookieFile(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", nil
	}
	abs, err := filepath.Abs(raw)
	if err != nil {
		return "", err
	}
	info, err := os.Stat(abs)
	if err != nil {
		return "", fmt.Errorf("cookies file: %w", err)
	}
	if !info.Mode().IsRegular() {
		return "", errors.New("cookies path must be a Netscape cookies.txt file, not a folder")
	}
	return abs, nil
}

func fanficFareFailureHint(tail, rawURL string) string {
	lowerURL, lowerTail := strings.ToLower(rawURL), strings.ToLower(tail)
	if strings.Contains(lowerURL, "fanfiction.net") && strings.Contains(lowerTail, "403") &&
		(strings.Contains(lowerTail, "forbidden") || strings.Contains(lowerTail, "client error")) {
		return "FanFiction.net returned HTTP 403 (Cloudflare) to FanFicFare's browser relay. Refresh Bookbooru's FFN browser session from Downloads → FanFiction.net, then retry here. FanFicFare remains the selected loader."
	}
	if strings.Contains(lowerURL, "archiveofourown.org") && strings.Contains(lowerTail, "429") {
		return "AO3 returned HTTP 429 (rate limited). Wait and retry, or use Bookbooru's native AO3 loader."
	}
	return ""
}

type fanficFareSavedSession struct {
	Cookie    string `json:"cookie"`
	UserAgent string `json:"user_agent"`
}

// materializeFanficFareSessionCookies turns Bookbooru's saved native browser
// session into the Netscape cookie file FanFicFare accepts. The returned path
// is inside staging, so credentials never become library/config data.
func (s *Server) materializeFanficFareSessionCookies(staging, rawURL string) (path, userAgent, label string, err error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return "", "", "", nil
	}
	host := strings.ToLower(strings.TrimPrefix(u.Hostname(), "www."))
	var dir, domain string
	switch host {
	case "fanfiction.net":
		dir, domain, label = "ffn", ".fanfiction.net", "FFN"
	case "archiveofourown.org":
		dir, domain, label = "ao3", ".archiveofourown.org", "AO3"
	case "ficbook.net":
		dir, domain, label = "ficbook", ".ficbook.net", "Ficbook"
	default:
		return "", "", "", nil
	}
	raw, err := os.ReadFile(filepath.Join(s.dataPath(), dir, "session.json"))
	if os.IsNotExist(err) {
		return "", "", label, nil
	}
	if err != nil {
		return "", "", label, err
	}
	var session fanficFareSavedSession
	if err := json.Unmarshal(raw, &session); err != nil || strings.TrimSpace(session.Cookie) == "" {
		return "", "", label, nil
	}
	var lines []string
	for _, item := range strings.Split(session.Cookie, ";") {
		name, value, ok := strings.Cut(strings.TrimSpace(item), "=")
		if !ok || strings.TrimSpace(name) == "" || strings.ContainsAny(name+value, "\r\n\t") {
			continue
		}
		lines = append(lines, fmt.Sprintf("%s\tTRUE\t/\tTRUE\t2147483647\t%s\t%s", domain, strings.TrimSpace(name), strings.TrimSpace(value)))
	}
	if len(lines) == 0 {
		return "", "", label, nil
	}
	path = filepath.Join(staging, "fanficfare-session-cookies.txt")
	if err := os.WriteFile(path, []byte("# Netscape HTTP Cookie File\n"+strings.Join(lines, "\n")+"\n"), 0o600); err != nil {
		return "", "", label, err
	}
	return path, strings.TrimSpace(session.UserAgent), label, nil
}

func fanficFareIsolatedEnv(staging, runtimeDir string) ([]string, error) {
	home := filepath.Join(staging, "home")
	for _, dir := range []string{"home", "home/.config", "home/.cache", "home/.local/share"} {
		if err := os.MkdirAll(filepath.Join(staging, dir), 0o700); err != nil {
			return nil, err
		}
	}
	env := os.Environ()
	for key, value := range map[string]string{
		"PYTHONPATH": runtimeDir, "PYTHONIOENCODING": "utf-8", "PYTHONUTF8": "1",
		"HOME": home, "USERPROFILE": home, "XDG_CONFIG_HOME": filepath.Join(home, ".config"),
		"XDG_CACHE_HOME": filepath.Join(home, ".cache"), "XDG_DATA_HOME": filepath.Join(home, ".local", "share"),
	} {
		env = setFanficFareEnv(env, key, value)
	}
	return env, nil
}

func (s *Server) runFanFicFareDownload(ctx context.Context, req downloadRequest) (retErr error) {
	state := s.loadFanficFareRuntimeState()
	runtimeDir := s.fanficFareRuntimeDir(state)
	if !s.fanficFareRuntimeReady(state) {
		return errors.New("FanFicFare runtime is not installed")
	}
	python := s.fanficFarePython()
	if python == "" {
		return errors.New("python 3 was not found")
	}
	format := strings.ToLower(strings.TrimSpace(req.Format))
	if format == "" {
		format = "epub"
	}
	if !fanficFareValidFormat(format) {
		return fmt.Errorf("FanFicFare does not support the %s format in Bookbooru", format)
	}
	if req.FanFicFareUpdate && format != "epub" {
		return errors.New("FanFicFare update only works with EPUB; disable Update or choose EPUB")
	}
	if req.FanFicFareUpdate && req.Force {
		return errors.New("choose either update or force overwrite, not both")
	}
	url := strings.TrimSpace(req.FanFicFareURL)
	if url == "" {
		return errors.New("paste a story URL")
	}
	begin, end, err := normalizeFanficFareRange(req.FanFicFareBegin, req.FanFicFareEnd)
	if err != nil {
		return err
	}
	if req.FanFicFareUpdate && (begin != "" || end != "") {
		return errors.New("chapter range cannot be combined with Update existing EPUB")
	}
	cookies, err := normalizeFanficFareCookieFile(req.FanFicFareCookies)
	if err != nil {
		return err
	}
	scope := req.scope()
	if scope.splits() {
		raw, err := s.runFanficFareProbe(ctx, "preview", url, cookies, req.FanFicFareDebug)
		if err != nil {
			return err
		}
		dec := json.NewDecoder(strings.NewReader(string(raw)))
		dec.UseNumber()
		var meta map[string]any
		if err := dec.Decode(&meta); err != nil {
			return fmt.Errorf("FanFicFare preview did not return valid metadata JSON: %w", err)
		}
		converted, err := mapFanficFareMetadata(meta, "preview", s.loadFanficFareRuntimeState().Version, "")
		if err != nil {
			return err
		}
		runs, err := scope.runs(chapterCountTotal(converted.Chapters))
		if err != nil {
			return fmt.Errorf("FanFicFare chapter count: %w", err)
		}
		for i, run := range runs {
			sub := req
			sub.SplitEvery = 0
			sub.ChapterStart, sub.ChapterEnd = run.Start, run.End
			sub.FanFicFareBegin, sub.FanFicFareEnd = strconv.Itoa(run.Start), strconv.Itoa(run.End)
			sub.SplitSeries, sub.NestedScope = true, true
			sub.ID = req.ID + int64(i)
			if err := s.runFanFicFareDownload(ctx, sub); err != nil {
				return err
			}
		}
		message := fmt.Sprintf("Saved FanFicFare story %q in %d range file(s) into %s.", converted.Title, len(runs), req.Gallery)
		s.recordRanobeResult("completed", message, "", req, 1, 1)
		s.jobs.Complete(message)
		return nil
	}
	cx := s.downloadGallery(req)
	if cx == nil {
		return errors.New("no active library")
	}
	req.GalleryDir = cx.GalleryPath
	if err := os.MkdirAll(s.fanficFareDir("jobs"), 0o700); err != nil {
		return err
	}
	if err := os.MkdirAll(s.fanficFareDir("logs"), 0o700); err != nil {
		return err
	}
	staging, err := os.MkdirTemp(s.fanficFareDir("jobs"), "job-")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(staging) }()
	logName := fmt.Sprintf("%s-%d.log", time.Now().UTC().Format("20060102-150405.000"), req.ID)
	logRel := path.Join("logs", logName)
	logPath := s.fanficFareDir("logs", logName)
	logFile, err := os.Create(logPath)
	if err != nil {
		return err
	}
	defer func() { _ = logFile.Close() }()
	logf := func(format string, args ...any) { _, _ = fmt.Fprintf(logFile, format+"\n", args...) }
	jobTitle := req.Title
	s.fanficFareRunStarted(logRel, jobTitle)
	defer func() {
		status := "completed"
		if retErr != nil {
			if ctx.Err() != nil {
				status = "cancelled"
			} else {
				status = "failed"
			}
		}
		s.fanficFareRunFinished(logRel, jobTitle, status, retErr)
	}()
	logf("FanFicFare %s | format=%s | %s", state.Version, format, time.Now().UTC().Format(time.RFC3339))
	logf("URL: %s", url)
	if req.FanFicFareUpdate {
		logf("Mode: update existing EPUB")
	} else if req.Force {
		logf("Mode: fresh download (force)")
	} else {
		logf("Mode: download")
	}
	userAgent := ""
	var browserProxy *fanficFareBrowserProxy
	if err := s.ensureNativeFFNBrowser(); err != nil {
		logf("Browser setup failed: %v", err)
		return fmt.Errorf("FanFicFare browser session: %w", err)
	}
	browserProxy, err = s.startFanficFareBrowserProxy(ctx)
	if err != nil {
		return fmt.Errorf("start FanFicFare browser relay: %w", err)
	}
	defer browserProxy.close()
	logf("Routing FanFicFare page requests through Bookbooru's verified Chrome browser session.")

	autoSession := ""
	if cookies == "" {
		generated, ua, label, sessionErr := s.materializeFanficFareSessionCookies(staging, url)
		if sessionErr != nil {
			logf("Could not read saved %s browser session: %v", label, sessionErr)
		} else if generated != "" {
			cookies, userAgent, autoSession = generated, ua, label
			logf("Using saved %s browser session cookies.", label)
		}
	}
	if cookies != "" {
		if err := s.importFanficFareCookiesToBrowser(cookies); err != nil {
			logf("Could not seed cookies into browser: %v", err)
			return fmt.Errorf("seed FanFicFare cookies: %w", err)
		}
		logf("Cookies loaded into the FanFicFare browser profile.")
	}

	existing := s.findFanficFareExisting(cx, req.ExistingFileID, url, "", "", "", format)
	if req.FanFicFareUpdate {
		if existing == nil {
			return errors.New("no existing FanFicFare EPUB found for that URL; untick Update to download it fresh")
		}
		if existing.Format != "epub" {
			return errors.New("only an existing FanFicFare EPUB can be updated")
		}
		logf("Existing file: %s", existing.Path)
		old, err := os.ReadFile(existing.Path)
		if err != nil {
			return fmt.Errorf("read existing FanFicFare EPUB: %w", err)
		}
		if err := os.WriteFile(filepath.Join(staging, "story.epub"), old, 0o600); err != nil {
			return err
		}
	}

	outName := "story." + format
	bridgePath, err := writeFanficFareBridge(staging)
	if err != nil {
		return err
	}
	args := []string{"-s", bridgePath, "--non-interactive", "--format", format, "--json-meta-file",
		"--option", "output_filename=" + outName, "--option", "continue_on_chapter_error=false",
		"--option", "include_subject_tags=" + strings.Join(fanficFareSubjectFields, ",")}
	for _, field := range fanficFareListFields {
		args = append(args, "--option", "join_string_"+field+"="+fanficFareListSep)
	}
	if req.FanFicFareUpdate {
		args = append(args, "--update-epub")
	} else if req.Force {
		args = append(args, "--force")
	}
	if req.FanFicFareDebug {
		args = append(args, "--debug")
	}
	if userAgent != "" {
		args = append(args, "--option", "user_agent="+userAgent)
	}
	if begin != "" {
		args = append(args, "--begin", begin)
	}
	if end != "" {
		args = append(args, "--end", end)
	}
	if req.FanFicFareProgress {
		args = append(args, "--progressbar")
	}
	if cookies != "" {
		args = append(args, "--mozilla-cookies", cookies)
	}
	args = append(args, url)
	cmd := exec.CommandContext(ctx, python, args...)
	cmd.Dir = staging
	cmd.Stdout, cmd.Stderr = logFile, logFile
	env, err := fanficFareIsolatedEnv(staging, runtimeDir)
	if err != nil {
		return err
	}
	if browserProxy != nil {
		env = setFanficFareEnv(env, "BOOKBOORU_FFF_BROWSER_PROXY", browserProxy.url)
	}
	cmd.Env = env
	s.jobs.Update(0, 1, "Downloading with FanFicFare…")
	logf("Running FanFicFare…")
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		tail := readTail(logPath, 1200)
		if hint := fanficFareFailureHint(tail, url); hint != "" {
			logf("Hint: %s", hint)
			return errors.New(hint)
		}
		if tail != "" {
			return fmt.Errorf("FanFicFare failed: %s", tail)
		}
		return fmt.Errorf("FanFicFare failed: %w", err)
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	outPath := filepath.Join(staging, outName)
	if err := validateFanficFareOutput(outPath, format); err != nil {
		logf("%v", err)
		if tail := readTail(logPath, 1200); tail != "" {
			return fmt.Errorf("%v: %s", err, tail)
		}
		return err
	}
	metaRaw, err := os.ReadFile(outPath + ".json")
	if err != nil {
		if tail := readTail(logPath, 1200); tail != "" {
			return fmt.Errorf("FanFicFare metadata JSON is missing: %w: %s", err, tail)
		}
		return fmt.Errorf("FanFicFare metadata JSON is missing: %w", err)
	}
	dec := json.NewDecoder(strings.NewReader(string(metaRaw)))
	dec.UseNumber()
	var meta map[string]any
	if err := dec.Decode(&meta); err != nil {
		return fmt.Errorf("FanFicFare metadata JSON is invalid: %w", err)
	}
	converted, err := mapFanficFareMetadata(meta, format, state.Version, logRel)
	if err != nil {
		if tail := readTail(logPath, 1200); tail != "" {
			return fmt.Errorf("%w: %s", err, tail)
		}
		return err
	}
	setDownloadBatchMeta(converted.Extra, req)
	if converted.Title != "" {
		jobTitle = converted.Title
	}
	if cookies != "" {
		if autoSession != "" {
			converted.Extra["fanficfare_cookie_session"] = autoSession
		} else {
			converted.Extra["fanficfare_cookies"] = cookies
		}
	}
	if begin != "" {
		converted.Extra["fanficfare_begin"] = begin
	}
	if end != "" {
		converted.Extra["fanficfare_end"] = end
	}
	if scope.active() && converted.Title != "" {
		originalTitle := converted.Title
		titleRuns, titleErr := scope.runs(chapterCountTotal(converted.Chapters))
		if titleErr != nil || len(titleRuns) == 0 {
			return fmt.Errorf("FanFicFare chapter range: %w", titleErr)
		}
		converted.Title = scope.partTitle(originalTitle, titleRuns[0])
		if req.SplitSeries {
			scope.applySplitSeries(&converted, originalTitle)
		}
	}
	storyID := extraStringValue(converted.Extra, "fanficfare_id")
	site := extraStringValue(converted.Extra, "fanficfare_site")
	siteAbbrev := extraStringValue(converted.Extra, "fanficfare_siteabbrev")
	if !scope.active() {
		if found := s.findFanficFareExisting(cx, 0, "", storyID, site, siteAbbrev, format); found != nil {
			existing = found
		}
	}
	var dest string
	if existing != nil {
		dest = existing.Path
		converted.WorkUID, converted.EditionUID = existing.WorkUID, existing.EditionUID
	} else {
		converted.WorkUID, converted.EditionUID = randomUID(), randomUID()
		base := fmt.Sprintf("%s - %s - %s_%s", safeDownloadName(converted.Author), safeDownloadName(converted.Title), safeDownloadName(siteAbbrev), safeDownloadName(storyID))
		dest, _ = uniqueDownloadTarget(downloadDestinationDir(req), base+"."+format)
	}
	data, err := os.ReadFile(outPath)
	if err != nil {
		return err
	}
	if err := s.commitDownloadedBook(req, dest, data, converted); err != nil {
		return fmt.Errorf("save FanFicFare download: %w", err)
	}
	logf("Imported %s", dest)
	if req.NestedScope {
		return nil
	}
	summary := fmt.Sprintf("Saved FanFicFare story %q into %s (%s).", converted.Title, req.Gallery, strings.ToUpper(format))
	s.recordRanobeResult("completed", summary, "", req, 1, 1)
	s.jobs.Complete(summary)
	logx.Infof("FanFicFare downloaded %s (%s): %s", converted.Title, format, filepath.Base(dest))
	return nil
}
