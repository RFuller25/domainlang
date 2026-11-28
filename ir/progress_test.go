package ir

import (
	"math"
	"testing"
)

// Without a Progress every handle is nil, and a nil handle does nothing —
// which is what lets every loop be written the same way watched or not.
func TestNilProgressCostsNothing(t *testing.T) {
	l := EnterLoop(&Context{}, "While", 1, 0, nil)
	if l != nil {
		t.Fatalf("EnterLoop without a Progress = %v, want nil", l)
	}
	l.Begin(int64(0))
	l.Lap(3, int64(0))
	l.Exit()
	if got := (*Progress)(nil).Snapshot(); got != nil {
		t.Errorf("nil Progress snapshot = %v", got)
	}
}

// A lap is only published after the display has asked for it, so a loop is
// read once per frame rather than once per lap.
func TestLapsArePublishedOnRequest(t *testing.T) {
	p := NewProgress()
	ctx := &Context{Progress: p}
	l := EnterLoop(ctx, "Repeat", 4, 10, nil)
	l.Lap(5, nil) // nobody has asked yet
	s := p.Snapshot()
	if len(s) != 1 || s[0].Published || s[0].Laps != 0 {
		t.Fatalf("before any request: %+v", s)
	}
	l.Lap(6, nil) // the snapshot asked
	s = p.Snapshot()
	if !s[0].Published || s[0].Laps != 6 || s[0].Total != 10 || math.Abs(s[0].Fraction-0.6) > 1e-9 {
		t.Fatalf("after a request: %+v", s[0])
	}
	if s[0].Kind != "Repeat" || s[0].Line != 4 {
		t.Errorf("kind/line = %q/%d", s[0].Kind, s[0].Line)
	}
	l.Lap(7, nil) // asked again by that snapshot
	l.Lap(8, nil) // but not since
	if s = p.Snapshot(); s[0].Laps != 7 {
		t.Errorf("laps = %d, want 7: only the first lap after a request publishes", s[0].Laps)
	}
	l.Exit()
	if s = p.Snapshot(); len(s) != 0 {
		t.Errorf("after Exit: %+v", s)
	}
}

// A While's fraction is how far its moving side has come toward the bound
// since the loop began — in either direction.
func TestMeasuredFractionRunsFromWhereTheLoopStarted(t *testing.T) {
	p := NewProgress()
	measure := func(v Value) (float64, float64, bool) { return float64(v.(int64)), 100, true }
	l := EnterLoop(&Context{Progress: p}, "While", 1, 0, measure)
	l.Begin(int64(20))
	p.Snapshot()
	l.Lap(1, int64(60))
	s := p.Snapshot()[0]
	if !s.Measured || s.Value != 60 || s.Target != 100 || math.Abs(s.Fraction-0.5) > 1e-9 {
		t.Fatalf("got %+v, want 60 of 20→100 = 0.5", s)
	}

	down := EnterLoop(&Context{Progress: p}, "While", 2, 0,
		func(v Value) (float64, float64, bool) { return float64(v.(int64)), 0, true })
	down.Begin(int64(80))
	p.Snapshot()
	down.Lap(1, int64(20))
	if s := p.Snapshot()[1]; math.Abs(s.Fraction-0.75) > 1e-9 {
		t.Errorf("counting down 80→0 at 20: fraction %v, want 0.75", s.Fraction)
	}
}

func TestTowardsClamps(t *testing.T) {
	for _, c := range []struct{ start, cur, target, want float64 }{
		{0, 50, 100, 0.5},
		{0, 150, 100, 1},   // past the bound
		{50, 10, 100, 0},   // moved away from it
		{100, 100, 100, 1}, // started at it
	} {
		if got := towards(c.start, c.cur, c.target); math.Abs(got-c.want) > 1e-9 {
			t.Errorf("towards(%v, %v, %v) = %v, want %v", c.start, c.cur, c.target, got, c.want)
		}
	}
}

// An outer loop counts its inner loop's progress as the part of its current
// lap that is done.
func TestInnerProgressCountsTowardTheOuterLap(t *testing.T) {
	p := NewProgress()
	ctx := &Context{Progress: p}
	outer := EnterLoop(ctx, "Repeat", 1, 4, nil)
	inner := EnterLoop(ctx, "Map Each", 2, 12, nil)
	p.Snapshot()
	outer.Lap(1, nil)
	inner.Lap(6, nil)
	s := p.Snapshot()
	if want := (1 + 0.5) / 4; math.Abs(s[0].Fraction-want) > 1e-9 {
		t.Errorf("outer fraction %v, want %v", s[0].Fraction, want)
	}
	if math.Abs(s[1].Fraction-0.5) > 1e-9 {
		t.Errorf("inner fraction %v, want 0.5", s[1].Fraction)
	}
	inner.Exit()
	outer.Exit()
}
