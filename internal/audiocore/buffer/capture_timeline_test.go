package buffer

import (
	"bytes"
	"testing"
	"time"
)

func TestCaptureBufferTimeline(t *testing.T) {
	// 4 s ring, 1 s samples at 48 kHz mono s16.
	cb, err := NewCaptureBuffer(4, 48000, 2, "test")
	if err != nil {
		t.Fatal(err)
	}
	anchor := time.Date(2026, 12, 13, 5, 0, 0, 0, time.UTC)
	chunk := bytes.Repeat([]byte{0x11}, 48000*2)
	// Write 5 chunks; WriteAt takes the capture time of the last sample.
	for i := 0; i < 5; i++ {
		data := make([]byte, len(chunk))
		for j := range data {
			data[j] = chunk[j] + byte(i)
		}
		lastSample := anchor.Add(time.Duration(i)*time.Second + 47999*time.Second/48000)
		if err := cb.WriteAt(data, lastSample, true); err != nil {
			t.Fatal(err)
		}
	}
	start := cb.StartTime()
	wantStart := anchor.Add(1 * time.Second)
	if !start.Equal(wantStart) {
		t.Fatalf("StartTime = %v, want %v", start, wantStart)
	}
	got, err := cb.ReadSegment(anchor.Add(2*time.Second), anchor.Add(3*time.Second))
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 48000*2 {
		t.Fatalf("segment len %d, want %d", len(got), 48000*2)
	}
	if got[0] != 0x13 || got[len(got)-1] != 0x13 {
		t.Fatalf("unexpected segment bytes: %x..%x", got[0], got[len(got)-1])
	}
}
