package winclip

import "testing"

func TestSeqTrackerFirstCallDoesNotFire(t *testing.T) {
	var s SeqTracker
	if s.Changed(10) {
		t.Fatal("first Changed should initialize, not report a change")
	}
	if s.Last() != 10 {
		t.Fatalf("last=%d", s.Last())
	}
}

func TestSeqTrackerDetectsChangeAndIgnoresSame(t *testing.T) {
	var s SeqTracker
	s.Reset(100)
	if s.Changed(100) {
		t.Fatal("same sequence should not fire")
	}
	if !s.Changed(101) {
		t.Fatal("increment should fire")
	}
	if s.Changed(101) {
		t.Fatal("duplicate should not fire again")
	}
}

func TestSeqTrackerWrapAround(t *testing.T) {
	var s SeqTracker
	s.Reset(^uint32(0))
	if !s.Changed(0) {
		t.Fatal("wrap from MaxUint32 to 0 must be treated as a change")
	}
}

func TestSeqTrackerSyncSuppressesPoll(t *testing.T) {
	var s SeqTracker
	s.Reset(5)
	s.Sync(9) // as if WM_CLIPBOARDUPDATE already handled 9
	if s.Changed(9) {
		t.Fatal("poll must not re-fire after Sync of the same sequence")
	}
	if !s.Changed(10) {
		t.Fatal("a later sequence should still fire")
	}
}
