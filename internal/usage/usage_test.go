package usage

import (
	"path/filepath"
	"testing"
	"time"
)

func TestTrackerUpdatesLocalEstimate(t *testing.T) {
	path := filepath.Join(t.TempDir(), "usage.json")
	tracker := NewTracker(path)
	now := time.Date(2026, 7, 5, 11, 0, 0, 0, time.UTC)

	if err := tracker.Record(Record{
		Provider:  "gemini",
		Model:     "gemini-default",
		Mode:      "review",
		Success:   true,
		StartedAt: now,
	}); err != nil {
		t.Fatalf("Record returned error: %v", err)
	}
	if err := tracker.Record(Record{
		Provider:  "gemini",
		Model:     "gemini-default",
		Mode:      "fix",
		Success:   false,
		StartedAt: now.Add(time.Minute),
	}); err != nil {
		t.Fatalf("Record returned error: %v", err)
	}

	report, err := tracker.Load()
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}
	entry := report.Providers["gemini"]
	if entry.LocalRequestCount != 2 {
		t.Fatalf("LocalRequestCount = %d, want 2", entry.LocalRequestCount)
	}
	if entry.LastUsedAt == nil || !entry.LastUsedAt.Equal(now.Add(time.Minute)) {
		t.Fatalf("LastUsedAt = %v, want %v", entry.LastUsedAt, now.Add(time.Minute))
	}
}
