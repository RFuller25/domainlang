package ir

import (
	"sync"
	"sync/atomic"
)

// Progress: saying how far a long loop has got.
//
// A `While` that runs fifty million laps, a search over a million states, a
// `Map Each` whose body takes a second per element — each leaves a terminal
// silent for as long as it runs, which looks exactly like a hang. A Progress
// is what a host installs on the Context (Context.Progress) to hear about such
// loops while they run; `domain run` draws it as a progress bar.
//
// Two goroutines meet here, and the design is about keeping the one that
// matters cheap. The run's goroutine enters a loop, reports each lap and
// leaves; a display goroutine asks, about ten times a second, what is running.
// A lap is reported with a single atomic load (Loop.Lap): the loop's counter
// is the loop's own variable, and it is only *published* — copied out under
// the lock, and the loop's condition measured — when the display has asked
// for it since the last lap. So a loop pays for being watched once per
// display frame, not once per lap, and a run with no Progress installed pays
// a nil check.
//
// Loops nest, and the display wants all of them: an outer `While` with a
// known target and an inner `For Each` doing the work are both worth a line.
// The stack is kept in order, outermost first.
type Progress struct {
	mu    sync.Mutex
	stack []*Loop
	seq   uint64
}

// NewProgress returns an empty Progress.
func NewProgress() *Progress { return &Progress{} }

// Measure reads a loop's condition against the current value: the side of the
// comparison that moves, and the bound it is moving toward. ok is false when
// either could not be computed (or is not a number) for this value, and the
// loop is then shown by its lap count alone until a later lap succeeds.
type Measure func(v Value) (cur, target float64, ok bool)

// Loop is one loop that is running. Its fields are written by the run's
// goroutine and read by the display's, always under Progress.mu, except want,
// which is the one flag the two share without it.
type Loop struct {
	p *Progress

	// Fixed at Enter.
	id      uint64
	kind    string
	line    int
	total   int64
	measure Measure

	want atomic.Bool

	// Published on request.
	laps      int64
	cur       float64
	target    float64
	start     float64
	hasStart  bool
	measured  bool
	published bool
}

// LoopStatus is a snapshot of one running loop, for display.
type LoopStatus struct {
	// ID tells two loops apart across snapshots: an inner loop entered afresh
	// on every lap of the outer one gets a new ID each time, so a display can
	// keep the history of one long run of a loop and drop a loop that keeps
	// restarting.
	ID   uint64
	Kind string // "While", "Repeat", "For Each", "Map Each", "Explore", …
	Line int    // source line of the loop, 0 when unknown
	Laps int64  // laps (or elements, or states) done so far
	// Total is the number of laps the loop will run, when that is known
	// before it starts (a Repeat, a For over a list, a Map Each). 0 means
	// unknown.
	Total int64
	// Fraction is how far the loop is through its work, from 0 to 1, or -1
	// when there is no way to tell: from Laps/Total, or for a While whose
	// condition compares a moving number against a bound, from how far that
	// number has moved toward the bound since the loop began.
	Fraction float64
	// Value and Target are the measured sides of a While's condition, when it
	// has one (Measured).
	Value, Target float64
	Measured      bool
	// Published is false for a loop whose lap count has not reached the
	// display yet. It is still worth a line ("starting…").
	Published bool
}

// progressOf finds the Progress for ctx, falling back to the evaluation in
// progress for the primitives whose Eval does not keep its Context.
func progressOf(ctx *Context) *Progress {
	if ctx == nil {
		ctx = currentCtx
	}
	if ctx == nil {
		return nil
	}
	return ctx.Progress
}

// EnterLoop records that a loop has started, when the run is being watched,
// and returns the handle it reports laps through. Without a Progress it
// returns nil, and every method of a nil *Loop does nothing — so a loop is
// written the same way whether or not anyone is watching.
//
// total is the number of laps when known up front, else 0. measure, when not
// nil, reads a While's condition (see Measure).
func EnterLoop(ctx *Context, kind string, line int, total int64, measure Measure) *Loop {
	p := progressOf(ctx)
	if p == nil {
		return nil
	}
	p.mu.Lock()
	p.seq++
	l := &Loop{p: p, id: p.seq, kind: kind, line: line, total: total, measure: measure}
	p.stack = append(p.stack, l)
	p.mu.Unlock()
	return l
}

// Lap reports that laps laps are done and the loop is about to go round with
// v. It is called on every lap, so it does nothing more than an atomic load
// unless the display has asked for a reading since the last one.
func (l *Loop) Lap(laps int64, v Value) {
	if l == nil || !l.want.Load() {
		return
	}
	l.publish(laps, v)
}

// publish copies the lap count out and measures the condition. The
// measurement runs here, on the run's goroutine, because evaluating an
// expression is not something the display's goroutine may do.
func (l *Loop) publish(laps int64, v Value) {
	l.want.Store(false)
	var cur, target float64
	ok := false
	if l.measure != nil && v != nil {
		cur, target, ok = l.measure(v)
	}
	l.p.mu.Lock()
	l.laps = laps
	l.published = true
	if ok {
		if !l.hasStart {
			l.start, l.hasStart = cur, true
		}
		l.cur, l.target, l.measured = cur, target, true
	}
	l.p.mu.Unlock()
}

// Begin measures the loop's condition before its first lap, so the start of
// a While's progress is where the loop actually started rather than where it
// was when the display first looked.
func (l *Loop) Begin(v Value) {
	if l == nil || l.measure == nil {
		return
	}
	l.publish(0, v)
}

// Exit records that the loop has finished. It is safe to defer, and safe on a
// nil handle.
func (l *Loop) Exit() {
	if l == nil {
		return
	}
	p := l.p
	p.mu.Lock()
	for i := len(p.stack) - 1; i >= 0; i-- {
		if p.stack[i] == l {
			p.stack = append(p.stack[:i], p.stack[i+1:]...)
			break
		}
	}
	p.mu.Unlock()
}

// Snapshot returns the loops running now, outermost first, and asks each of
// them for a fresh reading at its next lap.
func (p *Progress) Snapshot() []LoopStatus {
	if p == nil {
		return nil
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	out := make([]LoopStatus, 0, len(p.stack))
	for _, l := range p.stack {
		l.want.Store(true)
		s := LoopStatus{
			ID: l.id, Kind: l.kind, Line: l.line, Laps: l.laps, Total: l.total,
			Fraction: -1, Published: l.published,
		}
		if l.measured {
			s.Value, s.Target, s.Measured = l.cur, l.target, true
			s.Fraction = towards(l.start, l.cur, l.target)
		} else if l.total > 0 {
			s.Fraction = min(1, float64(l.laps)/float64(l.total))
		}
		out = append(out, s)
	}
	nestFractions(out)
	return out
}

// nestFractions folds each loop's progress into the lap of the loop around it.
// A Repeat 4 whose laps each run a Map Each over twelve elements is not at 0%
// for the whole first lap: six elements in, it is an eighth of the way through.
// So a loop that counts its laps against a known total takes the fraction of
// the loop inside it as the part of its current lap that is done — from the
// inside out, so three levels of nesting compose. A While measured by its
// condition keeps its own reading: its laps are not what it is counting.
func nestFractions(loops []LoopStatus) {
	for i := len(loops) - 2; i >= 0; i-- {
		outer, inner := &loops[i], loops[i+1]
		if outer.Total <= 0 || outer.Measured || inner.Fraction < 0 {
			continue
		}
		outer.Fraction = min(1, (float64(outer.Laps)+inner.Fraction)/float64(outer.Total))
	}
}

// towards is how far cur has moved from start toward target, clamped to
// [0, 1]. A bound the loop started at (or past) reads as done, and a value
// that has moved away from the bound reads as no progress rather than a
// negative one.
func towards(start, cur, target float64) float64 {
	span := target - start
	if span == 0 {
		return 1
	}
	f := (cur - start) / span
	return max(0, min(1, f))
}
