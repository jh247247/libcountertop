package detect

import (
	"testing"
	"time"

	"github.com/ygelfand/libcountertop/pkg/inference/wake"
)

func TestCandidateSettlesOnceAtPeakOrCrosses(t *testing.T) {
	e := New(2, nil)
	e.Threshold = func(int) float64 { return .7 }
	var events []wake.Detection
	var times []time.Time
	e.OnCandidate = func(d wake.Detection, id string, at time.Time) {
		if id != "second" || d.Slot != 1 || d.Cutoff != .7 {
			t.Fatalf("wrong model or slot: %s %+v", id, d)
		}
		events = append(events, d)
		times = append(times, at)
	}
	s := &slot{model: wake.Model{ID: "second", Kind: wake.KindOpenWakeWord}}
	now := time.Now()
	e.judge(1, s, .499, now)
	e.judge(1, s, .1, now.Add(time.Second))
	peak := now.Add(2 * time.Second)
	e.judge(1, s, .5, peak)
	e.judge(1, s, .3, peak.Add(NearMissSettle))
	if len(events) != 0 {
		t.Fatal("reported a low or unsettled score")
	}
	e.judge(1, s, .1, peak.Add(time.Second))
	e.judge(1, s, .1, peak.Add(2*time.Second))
	e.judge(1, s, .65, peak.Add(3*time.Second))
	cross := peak.Add(3100 * time.Millisecond)
	e.judge(1, s, .7, cross)
	e.judge(1, s, .9, cross.Add(Hold))
	e.judge(1, s, .88, cross.Add(Hold+time.Millisecond))
	if len(events) != 2 || events[0].Score != .5 || times[0] != peak || events[1].Score != .7 || times[1] != cross {
		t.Fatalf("want one settled miss and one wake, got %v at %v", events, times)
	}
}
