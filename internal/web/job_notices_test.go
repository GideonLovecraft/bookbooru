package web

import (
	"testing"

	"bookbooru/internal/models"
)

func TestJobNoticesCapture(t *testing.T) {
	s := &Server{}
	s.captureJobNotice(&models.JobState{JobType: models.JobTypeDownload, Summary: "Saved FFN story Emperor."})
	s.captureJobNotice(&models.JobState{JobType: models.JobTypeSync, Summary: "Sync done."})
	s.captureJobNotice(&models.JobState{JobType: models.JobTypeDownload, Summary: "Download cancelled"})
	notices := s.recentJobNotices()
	if len(notices) != 1 || notices[0].Kind != "download" || notices[0].Text != "Saved FFN story Emperor." {
		t.Fatalf("notices=%+v", notices)
	}
}
