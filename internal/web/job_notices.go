package web

import (
	"strings"

	"bookbooru/internal/models"
)

// jobNotice is a completed job result kept briefly so a fast queue rollover
// cannot replace the job status before the UI poll sees it.
type jobNotice struct {
	ID      int64
	Kind    string
	Text    string
	Partial bool
}

func (s *Server) captureJobNotice(st *models.JobState) {
	if st == nil || strings.TrimSpace(st.Summary) == "" {
		return
	}
	switch st.JobType {
	case models.JobTypeDownload, models.JobTypeConvert, models.JobTypeAO3Tags:
	default:
		return
	}
	if strings.HasSuffix(strings.ToLower(strings.TrimSpace(st.Summary)), "cancelled") {
		return
	}
	s.jobNoticeMu.Lock()
	defer s.jobNoticeMu.Unlock()
	s.jobNoticeSeq++
	s.jobNotices = append(s.jobNotices, jobNotice{
		ID: s.jobNoticeSeq, Kind: st.JobType, Text: st.Summary, Partial: st.Partial,
	})
	if len(s.jobNotices) > 32 {
		s.jobNotices = s.jobNotices[len(s.jobNotices)-32:]
	}
}

func (s *Server) recentJobNotices() []jobNotice {
	s.jobNoticeMu.Lock()
	defer s.jobNoticeMu.Unlock()
	out := make([]jobNotice, len(s.jobNotices))
	copy(out, s.jobNotices)
	return out
}
