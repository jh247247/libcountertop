package voicematch

import (
	"context"
	"errors"
	"time"

	"github.com/ygelfand/libcountertop/pkg/audio/capture"
	"github.com/ygelfand/libcountertop/pkg/audio/vad"
	"github.com/ygelfand/libcountertop/pkg/inference/voiceprint"
)

const (
	wakeBefore  = 1500 * time.Millisecond
	phraseAfter = 3 * time.Second
	voiced      = 0.5
	shortest    = 250 * time.Millisecond
	frame       = 20 * time.Millisecond
	retries     = 10

	// A post-wake clip at least this long identifies the speaker without the
	// pre-wake window, which can contain TV or other background speech.
	wakeEnough = 1500 * time.Millisecond
)

var ErrNoSpeech = errors.New("voicematch: no speech heard")

func wakeWindow(
	ctx context.Context,
	h *capture.History,
	at time.Time,
	mark int64,
	after time.Duration,
) ([]int16, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-time.After(time.Until(at.Add(after + frame))):
	}
	w, err := h.Window(mark, wakeBefore, after)
	for try := 0; errors.Is(err, capture.ErrNotYet) && try < retries; try++ {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(frame):
		}
		w, err = h.Window(mark, wakeBefore, after)
	}
	return w, err
}

func wakeClip(window []int16) ([]int16, time.Duration, error) {
	d, err := vad.New()
	if err != nil {
		return nil, 0, err
	}
	n := len(window) / vad.Chunk
	speech := make([]bool, n)
	for i := range n {
		p, err := d.Speech(window[i*vad.Chunk : (i+1)*vad.Chunk])
		if err != nil {
			return nil, 0, err
		}
		speech[i] = p >= voiced
	}
	var kept []int16
	for i := range n {
		if speech[i] || (i > 0 && speech[i-1]) || (i+1 < n && speech[i+1]) {
			kept = append(kept, window[i*vad.Chunk:(i+1)*vad.Chunk]...)
		}
	}
	took := time.Duration(len(kept)) * time.Second / voiceprint.SampleRate
	if took < shortest {
		return nil, took, ErrNoSpeech
	}
	clip := make([]int16, voiceprint.ClipSamples)
	for i := range clip {
		clip[i] = kept[i%len(kept)]
	}
	return clip, took, nil
}

// wakeClips prefers the speech after the wake detection, which is the user's
// request, and only adds the pre-wake window when that speech is too short to
// identify the speaker. This keeps background speech from before the wake word
// out of the voice print.
func wakeClips(window []int16, before time.Duration) ([][]int16, time.Duration, error) {
	cut := min(int(before/time.Millisecond)*voiceprint.SampleRate/1000, len(window))
	clip, took, err := wakeClip(window[cut:])
	if err == nil && took >= wakeEnough {
		return [][]int16{clip}, took, nil
	}

	var clips [][]int16
	if err == nil {
		clips = append(clips, clip)
	}
	whole, wholeTook, wholeErr := wakeClip(window)
	if wholeErr != nil {
		if len(clips) > 0 {
			return clips, took, nil
		}
		if err != nil {
			return nil, took, err
		}
		return nil, wholeTook, wholeErr
	}
	clips = append(clips, whole)
	return clips, max(took, wholeTook), nil
}
