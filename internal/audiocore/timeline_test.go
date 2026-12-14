package audiocore

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestTimelineTimeAtSample(t *testing.T) {
	manifest := `{
  "batch_id": "test",
  "sample_rate_hz": 48000,
  "bits": 16,
  "channels": 1,
  "anchor_utc": "2026-12-13T05:00:00.000Z",
  "anchor_sample": 0,
  "segments": [
    {"stream_start_sample": 0, "samples": 96000, "clip_id": "c1", "capture_start_utc": "2026-12-13T05:00:00.000Z"},
    {"stream_start_sample": 96000, "samples": 96000, "clip_id": "c2", "capture_start_utc": "2026-12-13T05:00:10.000Z"}
  ]
}`
	path := filepath.Join(t.TempDir(), "manifest.json")
	if err := os.WriteFile(path, []byte(manifest), 0o600); err != nil {
		t.Fatal(err)
	}
	tl, err := LoadTimeline(path)
	if err != nil {
		t.Fatal(err)
	}
	wantStart := time.Date(2026, 12, 13, 5, 0, 0, 0, time.UTC)
	if got := tl.TimeAtSample(0); !got.Equal(wantStart) {
		t.Fatalf("sample 0: got %v, want %v", got, wantStart)
	}
	if got := tl.TimeAtSample(47999); !got.Equal(wantStart.Add(47999 * time.Second / 48000)) {
		t.Fatalf("sample 47999: got %v", got)
	}
	wantSecond := time.Date(2026, 12, 13, 5, 0, 10, 0, time.UTC)
	if got := tl.TimeAtSample(96000); !got.Equal(wantSecond) {
		t.Fatalf("sample 96000: got %v, want %v", got, wantSecond)
	}
	if seg := tl.SegmentAt(96000); seg == nil || seg.ClipID != "c2" {
		t.Fatalf("segment at 96000: %+v", seg)
	}
}

func TestTimelineRejectsOverlap(t *testing.T) {
	manifest := `{
  "sample_rate_hz": 48000,
  "segments": [
    {"stream_start_sample": 0, "samples": 96000, "capture_start_utc": "2026-12-13T05:00:00.000Z"},
    {"stream_start_sample": 48000, "samples": 96000, "capture_start_utc": "2026-12-13T05:00:10.000Z"}
  ]
}`
	path := filepath.Join(t.TempDir(), "manifest.json")
	if err := os.WriteFile(path, []byte(manifest), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadTimeline(path); err == nil {
		t.Fatal("expected overlap error")
	}
}
