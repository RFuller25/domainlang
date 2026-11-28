// A progress bar for long loops under `domain run`.
//
// A program that spends twenty seconds in one `While` leaves the terminal
// silent for twenty seconds, which looks exactly like a hang. So `domain run`
// installs an ir.Progress on the run (ir/progress.go) and, once the program
// has been going for a moment, draws the loops it is inside as Bubble Tea
// progress bars on stderr:
//
//	While · line 12   ███████████████░░░░░░░  68%  34,012,440 → 50,000,001 · ~4s left
//	  Map Each · line 9   ████████████░░░░░░  61%  78 / 128
//
// A loop that knows how far it has to go (a Repeat, a For, a Map Each, a While
// whose condition compares a moving number with a bound) gets a bar; one that
// does not (a Fixed Point, an Explore) gets its lap count and how long it has
// been running.
//
// It is drawn only where it can help and cannot hurt:
//
//   - only when stderr is a terminal, so a CI log or a redirected stderr gets
//     nothing, and `--no-progress` or DOMAIN_PROGRESS=0 turns it off outright;
//   - only after the run has gone on for progressAfter, so the programs that
//     finish at once — nearly all of them — never show it;
//   - only for loops that have themselves been running a while, so an inner
//     loop entered a thousand times a second does not flicker;
//   - never for a program whose Innate Domain has a host of its own (a Game
//     Dev program owns the terminal).
//
// The program's own output still appears as it is printed. While the bar is
// up, every whole line written to stdout or stderr is handed to Bubble Tea,
// which prints it above the bar; the rest of the time it is written straight
// through, byte for byte. Output to a file or a pipe is never touched.
package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
	"time"

	"charm.land/bubbles/v2/progress"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/term"

	"domain/interp"
	"domain/ir"
)

// progressEnv turns the bar off for every run and every built binary when set
// to "0", "off", "false" or "no" — the switch for a user who never wants it,
// beside `--no-progress` for one run.
const progressEnv = "DOMAIN_PROGRESS"

// progressDisabledByEnv reports whether DOMAIN_PROGRESS turns the bar off.
func progressDisabledByEnv() bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv(progressEnv))) {
	case "0", "off", "false", "no":
		return true
	}
	return false
}

// loopMinTicks is how long a loop has to have been running before it gets a
// line. Measured in display ticks, not time, so it needs no clock in the loop.
const loopMinTicks = 3

// maxLoopLines caps the lines drawn: past a few levels of nesting the reader
// learns nothing more, and the terminal is not unlimited.
const maxLoopLines = 4

// runProgress is one run's progress display.
type runProgress struct {
	prog   *ir.Progress
	stderr *os.File
	start  time.Time

	// onInterrupt is what Ctrl+C does while the bar is up. Bubble Tea catches
	// the signal so it can put the terminal back, and then the run has to end
	// the way it would have without a bar.
	onInterrupt func()

	mu      sync.Mutex
	exited  chan struct{} // closed the moment the Bubble Tea program has stopped
	active  bool          // the Bubble Tea program is drawing
	p       *tea.Program  // while active
	done    bool
	stopped chan struct{} // closed when the display goroutine has finished
	outs    []*progressWriter
}

// startRunProgress installs a progress display on ctx when it should have
// one, and returns it (nil otherwise). The caller must call finish once the
// run is over, whatever its outcome.
//
// It also replaces ctx.Stdout and ctx.Stderr with writers that keep the
// program's output above the bar.
func startRunProgress(pipe *ir.Pipeline, ctx *ir.Context, stderr io.Writer, onInterrupt func()) *runProgress {
	f, ok := stderr.(*os.File)
	if !ok || !term.IsTerminal(f.Fd()) || progressDisabledByEnv() || os.Getenv("TERM") == "dumb" {
		return nil
	}
	if interp.HasOwnHost(pipe) {
		return nil
	}
	rp := &runProgress{
		prog: ir.NewProgress(), stderr: f, start: time.Now(),
		onInterrupt: onInterrupt, stopped: make(chan struct{}), exited: make(chan struct{}),
	}
	ctx.Progress = rp.prog
	ctx.Stdout = rp.wrap(ctx.Stdout)
	ctx.Stderr = rp.wrap(ctx.Stderr)
	go rp.run()
	return rp
}

// wrap returns a writer that routes w through the display while it is up.
// Output that does not go to a terminal is left alone: a bar on stderr cannot
// tangle with a file.
func (rp *runProgress) wrap(w io.Writer) io.Writer {
	f, ok := w.(*os.File)
	if !ok || !term.IsTerminal(f.Fd()) {
		return w
	}
	pw := &progressWriter{rp: rp, w: w, atLineStart: true}
	rp.outs = append(rp.outs, pw)
	return pw
}

// run waits out progressAfter and then draws until finish.
func (rp *runProgress) run() {
	defer close(rp.stopped)
	t := time.NewTimer(progressAfter)
	defer t.Stop()
	for {
		<-t.C
		rp.mu.Lock()
		if rp.done {
			rp.mu.Unlock()
			return
		}
		// The bar starts on a fresh line. A program halfway through printing
		// one would have it drawn after its own text, so wait for the line.
		if !rp.atLineStart() {
			rp.mu.Unlock()
			t.Reset(progressRedraw)
			continue
		}
		break
	}
	m := newProgressModel(rp)
	p := tea.NewProgram(m,
		tea.WithInput(nil),
		tea.WithOutput(rp.stderr),
		tea.WithFPS(20),
	)
	rp.p = p
	rp.active = true
	rp.mu.Unlock()

	_, err := p.Run()
	// Closed before anything takes the lock: a writer holding it may be
	// waiting to hand a line to the program that has just stopped, and this
	// is what tells it to stop waiting.
	close(rp.exited)
	if errors.Is(err, tea.ErrInterrupted) && rp.onInterrupt != nil {
		rp.onInterrupt()
	}
	rp.mu.Lock()
	rp.active = false
	rp.mu.Unlock()
}

// atLineStart reports whether every wrapped output is at the start of a line.
// Called with rp.mu held.
func (rp *runProgress) atLineStart() bool {
	for _, o := range rp.outs {
		if !o.atLineStart {
			return false
		}
	}
	return true
}

// finish takes the bar down and gives the terminal back exactly as the
// program left it. Output still waiting for the end of its line is written
// out first, after the bar has gone.
func (rp *runProgress) finish() {
	if rp == nil {
		return
	}
	rp.mu.Lock()
	rp.done = true
	p, active := rp.p, rp.active
	rp.mu.Unlock()
	if active {
		p.Send(progressDoneMsg{})
	}
	<-rp.stopped
	rp.mu.Lock()
	defer rp.mu.Unlock()
	for _, o := range rp.outs {
		if o.pending.Len() > 0 {
			_, _ = o.w.Write(o.pending.Bytes())
			o.pending.Reset()
		}
	}
}

// progressWriter is the program's stdout or stderr while a display may be up.
type progressWriter struct {
	rp          *runProgress
	w           io.Writer
	pending     bytes.Buffer // a partial line, held while the bar is up
	atLineStart bool         // the last byte written straight through was '\n'
}

func (pw *progressWriter) Write(b []byte) (int, error) {
	rp := pw.rp
	rp.mu.Lock()
	defer rp.mu.Unlock()
	if !rp.active {
		if len(b) > 0 {
			pw.atLineStart = b[len(b)-1] == '\n'
		}
		return pw.w.Write(b)
	}
	// Whole lines go above the bar; a partial one waits for the rest of
	// itself. Each line is the message Println would send, but sent with
	// Send, which gives up once the program has stopped — Println would wait
	// for it for ever, with this lock held.
	pw.pending.Write(b)
	for {
		line, err := pw.pending.ReadString('\n')
		if err != nil {
			// No newline: put the partial line back.
			pw.pending.Reset()
			pw.pending.WriteString(line)
			break
		}
		select {
		case <-rp.exited:
			// The bar has gone (an interrupt, or Bubble Tea failed): the
			// line goes straight through, as it would have without one.
			if _, err := pw.w.Write([]byte(line)); err != nil {
				return 0, err
			}
		default:
			rp.p.Send(tea.Println(strings.TrimSuffix(line, "\n"))())
		}
	}
	return len(b), nil
}

// ---------------------------------------------------------------------------
// The Bubble Tea model.
// ---------------------------------------------------------------------------

type progressTickMsg struct{}
type progressDoneMsg struct{}

func progressTick() tea.Cmd {
	return tea.Tick(progressRedraw, func(time.Time) tea.Msg { return progressTickMsg{} })
}

// loopHistory is what the display remembers about one loop between ticks: how
// many ticks it has been seen, and when its fraction was first read, for the
// estimate of how long is left.
type loopHistory struct {
	ticks     int
	firstSeen time.Time // when the loop first appeared, for how long it has run
	fracAt    time.Time // when its fraction was first read, for the estimate
	firstFrac float64
	frac      bool
}

// loopBars is the part of a progress display that does not care where it is
// drawn: it samples an ir.Progress, remembers each loop between samples, and
// renders the loops worth a line. `domain run` draws its lines in a Bubble Tea
// program of their own on stderr; the editor's run monitor draws them as a
// section of its screen. Both sample it on their own tick, from their own event
// loop, so it needs no lock.
type loopBars struct {
	loops   []ir.LoopStatus
	history map[uint64]*loopHistory
	bar     progress.Model
}

func newLoopBars() *loopBars {
	return &loopBars{
		history: map[uint64]*loopHistory{},
		bar:     progress.New(progress.WithDefaultBlend(), progress.WithoutPercentage()),
	}
}

// sample takes a fresh snapshot and ages the loops in it. A loop not in the
// snapshot has finished, and its history goes with it.
func (b *loopBars) sample(p *ir.Progress) {
	now := time.Now()
	b.loops = p.Snapshot()
	live := make(map[uint64]bool, len(b.loops))
	for _, l := range b.loops {
		live[l.ID] = true
		h := b.history[l.ID]
		if h == nil {
			h = &loopHistory{firstSeen: now}
			b.history[l.ID] = h
		}
		h.ticks++
		if !h.frac && l.Fraction >= 0 && l.Published {
			h.frac, h.firstFrac, h.fracAt = true, l.Fraction, now
		}
	}
	for id := range b.history {
		if !live[id] {
			delete(b.history, id)
		}
	}
}

// clear forgets every loop, for a run that has ended.
func (b *loopBars) clear() {
	b.loops = nil
	clear(b.history)
}

// lines renders the loops that have been running long enough to be worth a
// line, outermost first, at most maxLines of them (the last saying how many
// more there are). None is nil.
func (b *loopBars) lines(width, maxLines int) []string {
	var shown []ir.LoopStatus
	for _, l := range b.loops {
		if h := b.history[l.ID]; h != nil && h.ticks >= loopMinTicks {
			shown = append(shown, l)
		}
	}
	if len(shown) == 0 || maxLines <= 0 {
		return nil
	}
	extra := 0
	if len(shown) > maxLines {
		// The last line says what was left out, so it takes one loop's place.
		keep := max(1, maxLines-1)
		extra = len(shown) - keep
		shown = shown[:keep]
	}
	out := make([]string, 0, len(shown)+1)
	for i, l := range shown {
		out = append(out, b.loopLine(l, i, width))
	}
	if extra > 0 {
		out = append(out, dimStyle.Render(fmt.Sprintf("%s… %d more nested", strings.Repeat("  ", len(shown)+1), extra)))
	}
	return out
}

type progressModel struct {
	rp    *runProgress
	bars  *loopBars
	width int
	done  bool
}

func newProgressModel(rp *runProgress) progressModel {
	w := 80
	if tw, _, err := term.GetSize(rp.stderr.Fd()); err == nil && tw > 0 {
		w = tw
	}
	m := progressModel{rp: rp, bars: newLoopBars(), width: w}
	m.bars.sample(rp.prog)
	return m
}

func (m progressModel) Init() tea.Cmd { return progressTick() }

func (m progressModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case progressTickMsg:
		if m.done {
			return m, nil
		}
		m.bars.sample(m.rp.prog)
		return m, progressTick()
	case tea.WindowSizeMsg:
		m.width = msg.Width
	case progressDoneMsg:
		m.done = true
		return m, tea.Quit
	}
	return m, nil
}

func (m progressModel) View() tea.View {
	if m.done {
		// The last frame is empty, so the bar leaves nothing behind.
		return tea.NewView("")
	}
	lines := m.bars.lines(m.width, maxLoopLines+1)
	if len(lines) == 0 {
		return tea.NewView(dimStyle.Render("  running · " + formatElapsed(time.Since(m.rp.start))))
	}
	return tea.NewView(strings.Join(lines, "\n"))
}

var (
	labelStyle = lipgloss.NewStyle().Bold(true)
	dimStyle   = lipgloss.NewStyle().Faint(true)
)

// loopLine renders one loop: its name and line, a bar when it has a fraction,
// and the numbers that say how far it has got.
func (b *loopBars) loopLine(l ir.LoopStatus, depth, width int) string {
	indent := strings.Repeat("  ", depth+1)
	label := l.Kind
	if l.Line > 0 {
		label = fmt.Sprintf("%s · line %d", l.Kind, l.Line)
	}
	head := indent + labelStyle.Render(label)

	var detail []string
	switch {
	case l.Measured:
		detail = append(detail, fmt.Sprintf("%s → %s", formatNum(l.Value), formatNum(l.Target)))
		// A condition on a counter that rises by one a lap would say the
		// same number twice.
		if l.Published && float64(l.Laps) != l.Value {
			detail = append(detail, formatCount(int(l.Laps))+" laps")
		}
	case l.Total > 0:
		detail = append(detail, fmt.Sprintf("%s / %s", formatCount(int(l.Laps)), formatCount(int(l.Total))))
	default:
		noun := "laps"
		switch l.Kind {
		case "Explore":
			noun = "states"
		case "Unfold":
			noun = "elements"
		}
		detail = append(detail, formatCount(int(l.Laps))+" "+noun)
	}
	if h := b.history[l.ID]; h != nil {
		if eta, ok := estimate(h, l.Fraction); ok {
			detail = append(detail, "~"+eta+" left")
		} else {
			detail = append(detail, formatElapsed(time.Since(h.firstSeen)))
		}
	}
	tail := dimStyle.Render(strings.Join(detail, " · "))

	if l.Fraction < 0 {
		return head + "  " + tail
	}
	pct := fmt.Sprintf("%3.0f%%", l.Fraction*100)
	// The bar takes what the line has left, within reason: the numbers matter
	// more than its length.
	used := lipgloss.Width(head) + lipgloss.Width(tail) + len(pct) + 6
	bw := max(10, min(40, width-used))
	bar := b.bar
	bar.SetWidth(bw)
	return head + "  " + bar.ViewAs(l.Fraction) + " " + pct + "  " + tail
}

// estimate is how long a loop has left, from how far it has moved since the
// display first read its fraction. It says nothing until there is enough to
// go on: a second of history, and a fraction that has actually moved.
func estimate(h *loopHistory, frac float64) (string, bool) {
	if !h.frac || frac < 0 {
		return "", false
	}
	elapsed := time.Since(h.fracAt)
	moved := frac - h.firstFrac
	if elapsed < time.Second || moved <= 0.001 {
		return "", false
	}
	left := time.Duration(float64(elapsed) * (1 - frac) / moved)
	return formatETA(left), true
}

// formatElapsed is how long something has been running, to a tenth of a
// second under a minute and as minutes and seconds past it.
func formatElapsed(d time.Duration) string {
	if d < time.Minute {
		return fmt.Sprintf("%.1fs", d.Seconds())
	}
	return formatETA(d)
}

func formatETA(d time.Duration) string {
	switch {
	case d < time.Minute:
		return fmt.Sprintf("%ds", int(d.Round(time.Second)/time.Second))
	case d < time.Hour:
		return fmt.Sprintf("%dm%02ds", int(d/time.Minute), int(d%time.Minute/time.Second))
	}
	return fmt.Sprintf("%dh%02dm", int(d/time.Hour), int(d%time.Hour/time.Minute))
}

// formatNum renders a measured side of a condition: an integer with thousands
// separators, anything else to a few significant figures.
func formatNum(f float64) string {
	if f == float64(int64(f)) && f > -1e15 && f < 1e15 {
		return formatCount(int(f))
	}
	return fmt.Sprintf("%.4g", f)
}
