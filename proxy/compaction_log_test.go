package proxy

import "testing"

func TestCompactionTracker_Classify(t *testing.T) {
	tracker := newCompactionTracker()
	sid := "ses_test"

	_, post := tracker.classify(sid, `{"lastUserPreview":"hello"}`, 600)
	if post {
		t.Fatal("unexpected post-compaction on first entry")
	}

	req, post := tracker.classify(sid, `{"lastUserPreview":"`+compactionSummaryMarker+`"}`, 609)
	if !req {
		t.Fatal("expected compaction request marker")
	}
	if post {
		t.Fatal("unexpected post-compaction during summary request")
	}

	_, post = tracker.classify(sid, `{"lastUserPreview":"Continue if you have next steps"}`, 5)
	if !post {
		t.Fatal("expected post-compaction after history collapse")
	}
}