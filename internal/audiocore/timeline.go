package audiocore

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"time"
)

// TimelineSegment describes one contiguous range of the companion replay
// stream and the capture time of its first sample. A segment with Silence set
// still advances time; it exists so a batch can carry deliberate gaps.
type TimelineSegment struct {
	StreamStartSample int64     `json:"stream_start_sample"`
	Samples           int64     `json:"samples"`
	ClipID            string    `json:"clip_id"`
	CaptureStartUTC   time.Time `json:"capture_start_utc"`
	Silence           bool      `json:"silence"`
}

// Timeline maps a replayed ALSA stream's absolute sample index to the UTC time
// at which that sample was captured. The stream is expected to start at stream
// sample zero; the fork's companion source owns that contract.
type Timeline struct {
	BatchID      string            `json:"batch_id"`
	SampleRate   int               `json:"sample_rate_hz"`
	Bits         int               `json:"bits"`
	Channels     int               `json:"channels"`
	AnchorUTC    time.Time         `json:"anchor_utc"`
	AnchorSample int64             `json:"anchor_sample"`
	TotalSamples int64             `json:"total_samples"`
	Segments     []TimelineSegment `json:"segments"`
}

// LoadTimeline reads a companion batch manifest and validates the fields the
// capture path depends on.
func LoadTimeline(path string) (*Timeline, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read companion manifest %q: %w", path, err)
	}
	var timeline Timeline
	if err := json.Unmarshal(data, &timeline); err != nil {
		return nil, fmt.Errorf("parse companion manifest %q: %w", path, err)
	}
	if timeline.SampleRate <= 0 {
		return nil, fmt.Errorf("companion manifest %q: sample_rate_hz must be positive", path)
	}
	if len(timeline.Segments) == 0 {
		return nil, fmt.Errorf("companion manifest %q: no segments", path)
	}
	sort.SliceStable(timeline.Segments, func(i, j int) bool {
		return timeline.Segments[i].StreamStartSample < timeline.Segments[j].StreamStartSample
	})
	for i := range timeline.Segments {
		segment := &timeline.Segments[i]
		if segment.Samples < 0 {
			return nil, fmt.Errorf("companion manifest %q: segment %d has negative samples", path, i)
		}
		if segment.CaptureStartUTC.IsZero() {
			return nil, fmt.Errorf("companion manifest %q: segment %d has no capture_start_utc", path, i)
		}
		if i > 0 {
			prev := timeline.Segments[i-1]
			if segment.StreamStartSample < prev.StreamStartSample+prev.Samples {
				return nil, fmt.Errorf("companion manifest %q: segment %d overlaps the previous segment", path, i)
			}
		}
	}
	return &timeline, nil
}

// TimeAtSample returns the capture time of the sample at the given absolute
// stream index. Samples beyond the last segment are extrapolated from that
// segment, which keeps a replay running through a short tail without producing
// a zero timestamp.
func (t *Timeline) TimeAtSample(sample int64) time.Time {
	segment := t.SegmentAt(sample)
	if segment == nil {
		return time.Time{}
	}
	delta := sample - segment.StreamStartSample
	return segment.CaptureStartUTC.Add(sampleDuration(delta, t.SampleRate))
}

// SegmentAt returns the segment that contains sample. A sample in an
// inter-segment gap is attributed to the preceding segment.
func (t *Timeline) SegmentAt(sample int64) *TimelineSegment {
	if len(t.Segments) == 0 {
		return nil
	}
	index := sort.Search(len(t.Segments), func(i int) bool {
		return t.Segments[i].StreamStartSample > sample
	})
	if index == 0 {
		return &t.Segments[0]
	}
	return &t.Segments[index-1]
}

func sampleDuration(samples int64, rate int) time.Duration {
	if samples == 0 || rate <= 0 {
		return 0
	}
	return time.Duration(samples) * time.Second / time.Duration(rate)
}
