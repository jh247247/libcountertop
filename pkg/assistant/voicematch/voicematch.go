package voicematch

import (
	"context"
	"log/slog"
	"time"

	"github.com/ygelfand/libcountertop/pkg/audio/capture"
	"github.com/ygelfand/libcountertop/pkg/runtime/safe"
)

const Span = 5 * time.Second

type Embedder interface {
	Embed(clip []int16) ([]float32, error)
}

type Matcher struct {
	speech *capture.History
	embed  Embedder
	heard  func(at time.Time, clips [][]int16, prints [][]float32)
	missed func(at time.Time, err error)
}

func New(
	speech *capture.History,
	embed Embedder,
	heard func(at time.Time, clips [][]int16, prints [][]float32),
	missed func(at time.Time, err error),
) *Matcher {
	return &Matcher{speech: speech, embed: embed, heard: heard, missed: missed}
}

func (m *Matcher) Spoke(at time.Time) {
	mark := m.speech.MarkBefore(time.Since(at))
	safe.Go("voice match", func() { m.match(at, mark) })
}

func (m *Matcher) match(at time.Time, mark int64) {
	window, err := wakeWindow(context.Background(), m.speech, at, mark, phraseAfter)
	if err != nil {
		slog.Warn("voice match clip unavailable", "err", err)
		m.missed(at, err)
		return
	}
	clips, took, err := wakeClips(window, wakeBefore)
	if err != nil {
		slog.Info("voice match skipped", "speech_ms", took.Milliseconds(), "err", err)
		m.missed(at, err)
		return
	}
	var kept [][]int16
	var prints [][]float32
	var lastErr error
	for _, clip := range clips {
		start := time.Now()
		print, err := m.embed.Embed(clip)
		if err != nil {
			slog.Warn("voice match failed", "err", err)
			lastErr = err
			continue
		}
		slog.Debug(
			"voice print",
			"ms",
			time.Since(start).Milliseconds(),
			"speech_ms",
			took.Milliseconds(),
			"candidates",
			len(clips),
		)
		kept = append(kept, clip)
		prints = append(prints, print)
	}
	if len(prints) == 0 {
		m.missed(at, lastErr)
		return
	}
	m.heard(at, kept, prints)
}
