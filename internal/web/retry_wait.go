package web

import "time"

func (s *Server) setRetryWait(source string, wait time.Duration, reason string) {
	if wait <= 0 {
		s.clearRetryWait(source)
		return
	}
	s.retryWaitMu.Lock()
	s.retryWaitSource, s.retryWaitUntil, s.retryWaitReason = source, time.Now().Add(wait), reason
	s.retryWaitMu.Unlock()
}

func (s *Server) clearRetryWait(source string) {
	s.retryWaitMu.Lock()
	if s.retryWaitSource == source {
		s.retryWaitSource, s.retryWaitUntil, s.retryWaitReason = "", time.Time{}, ""
	}
	s.retryWaitMu.Unlock()
}

func (s *Server) retryWaitInfo(source string) (time.Time, string) {
	s.retryWaitMu.Lock()
	until, reason := s.retryWaitUntil, s.retryWaitReason
	same := s.retryWaitSource == source
	s.retryWaitMu.Unlock()
	if same && until.After(time.Now()) {
		return until, reason
	}
	return time.Time{}, ""
}
