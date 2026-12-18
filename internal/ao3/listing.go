package ao3

import (
	"context"
	"strconv"
	"strings"
)

const maxSeriesPages = 50

// FetchListing loads a search/listing URL or a direct work URL. With
// includeSeries set, series linked from the loaded works are expanded too, the
// same way ao3downloader follows series links from a listing.
func (c *Client) FetchListing(ctx context.Context, rawURL string, includeSeries bool) (*SearchPage, error) {
	direct := WorkIDFromURL(rawURL) > 0
	var page *SearchPage
	if direct {
		wp, err := c.FetchWork(ctx, rawURL)
		if err != nil {
			return nil, err
		}
		page = &SearchPage{URL: wp.URL, Total: 1, Page: 1, Works: []Work{wp.Work}}
	} else {
		p, err := c.FetchSearch(ctx, rawURL)
		if err != nil {
			return nil, err
		}
		page = p
	}
	if !includeSeries {
		return page, nil
	}
	seenWork := make(map[int64]bool, len(page.Works))
	for _, work := range page.Works {
		if work.ID != 0 {
			seenWork[work.ID] = true
		}
	}
	seenSeries := map[string]bool{}
	loadedSeries := seriesID(page.URL)
	for _, work := range page.Works {
		for _, s := range work.Series {
			if s.URL == "" || seenSeries[s.URL] || (loadedSeries != 0 && seriesID(s.URL) == loadedSeries) {
				continue
			}
			seenSeries[s.URL] = true
			next := s.URL
			for count := 0; next != "" && count < maxSeriesPages; count++ {
				sp, err := c.FetchSearch(ctx, next)
				if err != nil {
					return nil, err
				}
				for _, sw := range sp.Works {
					if sw.ID == 0 || seenWork[sw.ID] {
						continue
					}
					seenWork[sw.ID] = true
					page.Works = append(page.Works, sw)
				}
				next = sp.NextURL
			}
		}
	}
	if direct {
		page.Total = len(page.Works)
	}
	return page, nil
}

func seriesID(raw string) int64 {
	if i := strings.Index(raw, "/series/"); i >= 0 {
		raw = raw[i+len("/series/"):]
		if j := strings.IndexAny(raw, "/?"); j >= 0 {
			raw = raw[:j]
		}
		id, _ := strconv.ParseInt(raw, 10, 64)
		return id
	}
	return 0
}
