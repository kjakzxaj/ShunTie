package winclip

// SeqTracker notices when the Windows clipboard sequence number changes.
// Comparison is inequality, not greater-than, because the counter can wrap.
type SeqTracker struct {
	last   uint32
	inited bool
}

// Reset records the current sequence so the next Changed call only
// reports a later change.
func (s *SeqTracker) Reset(n uint32) {
	s.last = n
	s.inited = true
}

// Sync records n as already seen without reporting a change.
func (s *SeqTracker) Sync(n uint32) {
	s.last = n
	s.inited = true
}

// Changed reports whether n differs from the last observed value.
// The first call initializes the tracker and returns false.
func (s *SeqTracker) Changed(n uint32) bool {
	if !s.inited {
		s.last = n
		s.inited = true
		return false
	}
	if n == s.last {
		return false
	}
	s.last = n
	return true
}

// Last returns the last observed sequence number.
func (s *SeqTracker) Last() uint32 { return s.last }
