package web

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"bookbooru/internal/book"
	"bookbooru/internal/ranobelib"
	"bookbooru/internal/shared/logx"
)

func (s *Server) runRanobeScopedDownload(ctx context.Context, req downloadRequest, c *ranobelib.Client, novel *ranobelib.Novel, selected []ranobelib.Chapter, runs []chapterRun) error {
	scope := req.scope()
	lang := firstNonEmpty(req.Lang, "ru")
	novelTitle := novel.Title()
	novelURL := ranobelib.NovelURL(novel.SlugURL)
	summary := ranobelib.SummaryPlain(novel.Summary)
	sourceTags := novel.TagNames()
	author := novel.Author()
	totalChapters := 0
	for _, run := range runs {
		totalChapters += run.End - run.Start + 1
	}
	s.jobs.Update(0, totalChapters, "Loading RanobeLIB chapters…")
	if req.Force {
		seenVolumes := map[string]bool{}
		for _, ch := range selected {
			vol := firstNonEmpty(strings.TrimSpace(ch.Volume), "1")
			if !seenVolumes[vol] {
				seenVolumes[vol] = true
				_ = os.RemoveAll(ranobeCheckpointVolumeDir(s.dataPath(), novel.ID, vol))
			}
		}
	}
	chaptersHTML := make([]ranobelib.EbookChapter, 0, totalChapters)
	var translator, usedBranchLabel string
	teamSeen := map[string]bool{}
	processed := 0
	for _, run := range runs {
		for i := run.Start; i <= run.End; i++ {
			ch := selected[i-1]
			branch := pickRanobeBranch(ch, req.BranchID)
			if translator == "" {
				usedBranchLabel = strconv.FormatInt(branch.BranchID, 10)
			}
			if teams := ranobeTeams(branch); teams != "" {
				for _, part := range strings.Split(teams, ", ") {
					k := strings.ToLower(strings.TrimSpace(part))
					if k != "" && !teamSeen[k] {
						teamSeen[k] = true
						if translator != "" {
							translator += ", "
						}
						translator += strings.TrimSpace(part)
					}
				}
			}
			vol := firstNonEmpty(strings.TrimSpace(ch.Volume), "1")
			branchDir := ranobeCheckpointBranchDir(ranobeCheckpointVolumeDir(s.dataPath(), novel.ID, vol), branch.BranchID)
			key, cacheable := ranobeCheckpointChapterKey(ch.ID)
			var html string
			cached := false
			if cacheable {
				var err error
				html, err = readChapterCheckpoint(branchDir, key)
				if err == nil && html != "" {
					cached = true
				} else if !isChapterCheckpointMissing(err) {
					return fmt.Errorf("read RanobeLIB chapter %s.%s checkpoint: %w", ch.Volume, ch.Number, err)
				}
			}
			if !cached {
				content, err := c.GetChapterContent(ctx, req.Slug, ch.Volume, ch.Number, branch.BranchID)
				if err != nil && ranobelib.IsUnauthorized(err) && s.refreshRanobe(ctx, c) {
					content, err = c.GetChapterContent(ctx, req.Slug, ch.Volume, ch.Number, branch.BranchID)
				}
				if err != nil {
					return fmt.Errorf("chapter %s.%s: %w", ch.Volume, ch.Number, err)
				}
				html = ranobelib.RenderDoc(content.Content, content.Attachments, ranobeResolveImage)
				if cacheable {
					if err := writeChapterCheckpoint(branchDir, key, html); err != nil {
						return fmt.Errorf("save RanobeLIB chapter %s.%s checkpoint: %w", ch.Volume, ch.Number, err)
					}
				}
			}
			chaptersHTML = append(chaptersHTML, ranobelib.EbookChapter{Title: ranobeChapterTitle(ch), HTML: html})
			processed++
			s.jobs.Update(processed, totalChapters, fmt.Sprintf("RanobeLIB chapter %s (%d/%d)", ch.Number, processed, totalChapters))
		}
	}
	offset := 0
	for partIndex, run := range runs {
		count := run.End - run.Start + 1
		title := scope.partTitle(novelTitle, run)
		ebook := ranobelib.Ebook{
			Title: title, Author: author, Series: novelTitle, SeriesIndex: strconv.Itoa(partIndex + 1),
			Language: lang, Description: summary, SourceURL: novelURL, SourceID: strconv.FormatInt(novel.ID, 10),
			Publisher: novel.PublisherName(), Translator: translator, Year: novel.Year(),
			Tags: sourceTags, CoverURL: novel.CoverURL(), Chapters: chaptersHTML[offset : offset+count],
		}
		offset += count
		var epub bytes.Buffer
		if err := ranobelib.BuildEPUB(ctx, c, ebook, &epub); err != nil {
			return fmt.Errorf("build scoped RanobeLIB EPUB: %w", err)
		}
		base := fmt.Sprintf("ranobelib_%d - %s - %s - %s", novel.ID, safeDownloadName(title), safeDownloadName(firstNonEmpty(author, "Unknown")), run.rangeSuffix())
		path, _ := uniqueDownloadTarget(downloadDestinationDir(req), base+".epub")
		tags := make([]book.Tag, 0, len(sourceTags))
		for _, name := range sourceTags {
			tags = append(tags, book.Tag{Name: name, Category: "general"})
		}
		meta := book.Metadata{
			WorkUID: randomUID(), EditionUID: randomUID(), IsOriginal: true,
			Translator: translator, Publisher: novel.PublisherName(), Title: title, Author: author,
			Type: book.TypeLightNovel, Series: novelTitle, SeriesIndex: strconv.Itoa(partIndex + 1),
			Language: lang, Summary: summary, Status: ranobeStatus(novel.StatusLabel()),
			Chapters: strconv.Itoa(count), Year: novel.Year(), Source: novelURL, Tags: tags,
			Extra: map[string]any{
				"ranobelib_id": novel.ID, "ranobelib_volume": selected[run.Start-1].Volume,
				"ranobelib_slug": novel.SlugURL, "ranobelib_branch_id": usedBranchLabel,
				"ranobelib_branch": translator, "downloaded_at": time.Now().UTC().Format(time.RFC3339Nano),
			},
		}
		if err := s.commitDownloadedBook(req, path, epub.Bytes(), meta); err != nil {
			return fmt.Errorf("save RanobeLIB EPUB: %w", err)
		}
		logx.Infof("RanobeLIB downloaded scoped %s %s: %s", novel.SlugURL, run.rangeSuffix(), path)
	}
	message := fmt.Sprintf("Saved %d scoped RanobeLIB EPUB file(s) into %s.", len(runs), req.Gallery)
	s.recordRanobeResult("completed", message, "", req, totalChapters, processed)
	s.jobs.Complete(message)
	return nil
}
