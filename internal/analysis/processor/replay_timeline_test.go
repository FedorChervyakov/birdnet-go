package processor

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTimelineDynamicThresholdUsesCaptureTime(t *testing.T) {
	p := newTestProcessor()
	anchor := time.Date(2026, 12, 13, 5, 0, 0, 0, time.UTC)
	baseThreshold := float32(0.80)

	p.addSpeciesToDynamicThresholdsAt("test species", "Testus speciesus", baseThreshold, anchor, true)
	dt := p.DynamicThresholds["test species"]
	require.NotNil(t, dt)
	assert.True(t, dt.Timeline)
	assert.Equal(t, anchor, dt.FirstCreated)
	assert.Equal(t, anchor, dt.LastTriggered)
	assert.Equal(t, anchor, dt.Timer, "new entries start with the creation time as timer")

	learnAt := anchor.Add(3 * time.Second)
	p.LearnFromApprovedDetectionAt("test species", "Testus speciesus", 0.95, baseThreshold, learnAt, true)
	assert.Equal(t, 1, dt.Level)
	assert.Equal(t, learnAt, dt.LastTriggered)
	assert.Equal(t, learnAt.Add(24*time.Hour), dt.Timer)

	// Active on capture time even though the anchor is in wall-clock history.
	adjusted := p.getAdjustedConfidenceThresholdAt("test species", baseThreshold, false, anchor.Add(10*time.Second), true)
	assert.InDelta(t, 0.60, adjusted, 0.001, "threshold should be 75% of base while capture-time active")

	// Expires when the capture clock passes the validity timer.
	adjusted = p.getAdjustedConfidenceThresholdAt("test species", baseThreshold, false, anchor.Add(25*time.Hour), true)
	assert.InDelta(t, 0.80, adjusted, 0.001, "threshold should reset to base after capture-time expiry")
	assert.Equal(t, 0, dt.Level)
}

func TestTimelineThresholdSkippedByWallClockCleanupAndPersistence(t *testing.T) {
	p := newTestProcessor()
	anchor := time.Now().UTC().Add(-48 * time.Hour)
	baseThreshold := float32(0.80)

	p.addSpeciesToDynamicThresholdsAt("test species", "Testus speciesus", baseThreshold, anchor, true)
	p.LearnFromApprovedDetectionAt("test species", "Testus speciesus", 0.95, baseThreshold, anchor.Add(3*time.Second), true)
	dt := p.DynamicThresholds["test species"]
	require.NotNil(t, dt)
	require.True(t, dt.Timer.Before(time.Now()), "timer must be expired on wall clock for this test")

	p.cleanUpDynamicThresholds()
	assert.Contains(t, p.DynamicThresholds, "test species", "wall-clock cleanup must skip timeline entries")

	dbThresholds, expired := p.convertThresholdsForPersistence(p.Settings)
	assert.Empty(t, expired, "timeline entries must not be evicted as wall-clock expired")
	require.Len(t, dbThresholds, 1)
	assert.Equal(t, "test species", dbThresholds[0].SpeciesName)
	assert.Equal(t, dt.Timer, dbThresholds[0].ExpiresAt)
	assert.Equal(t, anchor.Add(3*time.Second), dbThresholds[0].LastTriggered)
	assert.Equal(t, anchor, dbThresholds[0].FirstCreated)
}

func TestGenerateClipNameAtUsesCaptureTime(t *testing.T) {
	p := &Processor{}
	settings := newTestProcessor().Settings
	settings.Realtime.Audio.Export.Type = "wav"

	anchor := time.Date(2026, 12, 13, 5, 0, 0, 0, time.UTC)
	got := p.generateClipNameAt(settings, "Gymnorhina tibicen", 0.98, anchor)
	assert.Equal(t, "2026/12/gymnorhina_tibicen_98p_20261213T050000Z.wav", got)
}
