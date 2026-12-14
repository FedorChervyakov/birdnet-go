package processor

import (
	"testing"
	"time"
)

func TestEventTrackerAtUsesEventTimeline(t *testing.T) {
	tracker := NewEventTracker(15 * time.Second)
	base := time.Date(2026, 12, 13, 5, 0, 0, 0, time.UTC)
	const common = "Pied Currawong"
	const scientific = "Strepera graculina"

	if !tracker.TrackEventWithNamesAt(common, scientific, DatabaseSave, base) {
		t.Fatal("first event should be allowed")
	}
	if tracker.TrackEventWithNamesAt(common, scientific, DatabaseSave, base.Add(14*time.Second)) {
		t.Fatal("event within 15 s capture interval should be throttled")
	}
	if !tracker.TrackEventWithNamesAt(common, scientific, DatabaseSave, base.Add(15*time.Second)) {
		t.Fatal("event at 15 s capture interval should be allowed")
	}
	if !tracker.TrackEventWithNamesAt("", "Turdus migratorius", LogToFile, base) {
		t.Fatal("scientific-name fallback should work")
	}
}
