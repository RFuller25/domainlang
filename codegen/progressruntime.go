package codegen

// The progress bar a compiled program draws for a long loop.
//
// It is the compiled half of ir/progress.go and cmd/domain/run_progress.go,
// and it says the same things: which loop is running, how far through it is
// when that can be known, how many laps it has done and roughly how long is
// left. It is drawn by the standard library alone, because a binary with no
// other reason to name a module is built without one (codegen/deps.go) — a
// progress bar is not a reason to change how every program with a loop is
// built.
//
// The rules are the interpreter's:
//
//   - only when stderr is a terminal, and never with DOMAIN_PROGRESS=0;
//   - only after the program has run for half a second, and only for a loop
//     that has itself been running for a few frames;
//   - the program's output is never altered: while the bar is up, stdout and
//     stderr are pipes the runtime copies to the real ones, wiping the bar
//     before each write and drawing it again after, and a stream that is not
//     a terminal is not touched at all.
//
// A loop costs one comparison of two locals per lap, bar or no bar: it keeps
// the lap at which it should next look (dmLoop.next), and only then makes the
// nil check and the atomic load that say whether the display wants a reading.
// A check on every lap was not free — an atomic load in a tight loop keeps the
// compiler from holding the loop's state in registers, and doubled the time of
// a loop whose body is one addition. next spaces the looks about two
// milliseconds apart whatever a lap costs, so a slow loop is still reported
// promptly and a fast one is barely touched; without a bar it never looks
// again.
//
// Every way out of the program takes the bar down first: main's own end, a
// panic unwinding through main (its deferred stop runs before the runtime
// prints the panic), dmFail, and Ctrl+C.

// progressDeclName is the helper every instrumented loop pulls in.
const progressDeclName = "dmProgress"

var progressImports = []string{"fmt", "os", "os/signal", "strings", "sync", "sync/atomic", "time", "math"}

const declProgress = `// dmProg is the progress display, or nil when there is none: stderr is not a
// terminal, or DOMAIN_PROGRESS turned it off.
var dmProg *dmProgress

type dmProgress struct {
	mu      sync.Mutex
	stack   []*dmLoop
	seq     uint64
	start   time.Time
	shown   bool // the bar is on the screen
	partial bool // the program is part-way through a line: wait to draw
	width   int
	line    string
	ticks   map[uint64]int
	fracAt  map[uint64]time.Time
	fracIn  map[uint64]float64
	tailMax map[uint64]int // the longest tail each loop's line has had

	errOut  *os.File // the real stderr, where the bar is drawn
	copies  sync.WaitGroup
	closers []*os.File
	realOut *os.File // what os.Stdout was, put back when the bar comes down
	realErr *os.File
	quit    chan struct{}
	stopped chan struct{}
	once    sync.Once
}

// dmLoopView is a copy of what a dmLoop has published, for drawing: the loop
// itself holds the flag the two goroutines share, and is never copied.
type dmLoopView struct {
	id          uint64
	kind        string
	line        int
	total, laps int64
	cur, target float64
	measured    bool
}

type dmLoop struct {
	p        *dmProgress
	id       uint64
	kind     string
	line     int
	total    int64
	want     atomic.Bool
	laps     int64
	lastN    int64 // the lap and the time of the last look, for spacing them
	lastT    time.Time
	step     int64
	cur      float64
	target   float64
	start    float64
	hasStart bool
	measured bool
}

// dmProgressStart turns the display on when stderr is a terminal. It is the
// first thing main does.
func dmProgressStart() {
	switch strings.ToLower(strings.TrimSpace(os.Getenv("DOMAIN_PROGRESS"))) {
	case "0", "off", "false", "no":
		return
	}
	if os.Getenv("TERM") == "dumb" || !dmIsTerminal(os.Stderr) {
		return
	}
	p := &dmProgress{
		start: time.Now(), errOut: os.Stderr, width: 80,
		ticks: map[uint64]int{}, fracAt: map[uint64]time.Time{}, fracIn: map[uint64]float64{},
		tailMax: map[uint64]int{},
		quit: make(chan struct{}), stopped: make(chan struct{}),
	}
	if n, err := fmt.Sscan(os.Getenv("COLUMNS"), &p.width); n != 1 || err != nil || p.width < 20 {
		p.width = 80
	}
	p.realOut, p.realErr = os.Stdout, os.Stderr
	if dmIsTerminal(os.Stdout) {
		os.Stdout = p.through(os.Stdout)
	}
	os.Stderr = p.through(os.Stderr)
	dmProg = p
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt)
	go func() {
		if _, ok := <-sig; ok {
			dmProgressStop()
			os.Exit(130)
		}
	}()
	go p.draw()
}

func dmIsTerminal(f *os.File) bool {
	fi, err := f.Stat()
	return err == nil && fi.Mode()&os.ModeCharDevice != 0
}

// through returns a pipe whose contents are copied to real, with the bar
// wiped before each write and drawn again after.
func (p *dmProgress) through(real *os.File) *os.File {
	r, w, err := os.Pipe()
	if err != nil {
		return real
	}
	p.closers = append(p.closers, w)
	p.copies.Add(1)
	go func() {
		defer p.copies.Done()
		buf := make([]byte, 32<<10)
		for {
			n, err := r.Read(buf)
			if n > 0 {
				p.mu.Lock()
				p.wipe()
				real.Write(buf[:n])
				p.partial = buf[n-1] != '\n'
				p.mu.Unlock()
			}
			if err != nil {
				return
			}
		}
	}()
	return w
}

// dmProgressStop takes the bar down and waits until everything the program
// wrote has reached the terminal. Safe to call more than once.
func dmProgressStop() {
	p := dmProg
	if p == nil {
		return
	}
	p.once.Do(func() {
		close(p.quit)
		<-p.stopped
		for _, w := range p.closers {
			w.Close()
		}
		p.copies.Wait()
		p.mu.Lock()
		p.wipe()
		p.mu.Unlock()
		// Anything written from here on — dmFail's own message — goes
		// straight to the terminal.
		os.Stdout, os.Stderr = p.realOut, p.realErr
	})
}

// wipe clears the bar's line. Called with p.mu held.
func (p *dmProgress) wipe() {
	if p.shown {
		p.errOut.WriteString("\r\x1b[K")
		p.shown = false
	}
}

func (p *dmProgress) draw() {
	defer close(p.stopped)
	t := time.NewTicker(100 * time.Millisecond)
	defer t.Stop()
	for {
		select {
		case <-p.quit:
			return
		case <-t.C:
		}
		line := p.render()
		p.mu.Lock()
		if line != "" && !p.partial && time.Since(p.start) >= 500*time.Millisecond {
			p.errOut.WriteString("\r" + line + "\x1b[K")
			p.shown = true
		} else {
			p.wipe()
		}
		p.mu.Unlock()
	}
}

// render picks the loop to show — the outermost one that has been running a
// while and knows how far it has to go, or failing that the outermost one —
// and draws its line.
func (p *dmProgress) render() string {
	p.mu.Lock()
	type snap struct {
		l    dmLoopView
		frac float64
	}
	var all []snap
	var old []bool
	live := map[uint64]bool{}
	for _, l := range p.stack {
		l.want.Store(true)
		live[l.id] = true
		p.ticks[l.id]++
		f := -1.0
		if l.measured {
			f = dmTowards(l.start, l.cur, l.target)
		} else if l.total > 0 {
			f = math.Min(1, float64(l.laps)/float64(l.total))
		}
		all = append(all, snap{l: dmLoopView{kind: l.kind, line: l.line, total: l.total, laps: l.laps,
			cur: l.cur, target: l.target, measured: l.measured, id: l.id}, frac: f})
		old = append(old, p.ticks[l.id] >= 3)
	}
	// Each loop's progress is part of the lap of the loop around it: a Repeat
	// 4 six elements into the Map Each of its first lap is an eighth done,
	// not at nothing. From the inside out, so nesting composes; a While
	// measured by its condition keeps its own reading.
	for i := len(all) - 2; i >= 0; i-- {
		o, in := &all[i], all[i+1]
		if o.l.total > 0 && !o.l.measured && in.frac >= 0 {
			o.frac = math.Min(1, (float64(o.l.laps)+in.frac)/float64(o.l.total))
		}
	}
	// Only loops that have been running a while are worth a line; an inner
	// loop entered a thousand times a second has still counted above.
	var snaps []snap
	for i, s := range all {
		if old[i] {
			snaps = append(snaps, s)
		}
	}
	for id := range p.ticks {
		if !live[id] {
			delete(p.ticks, id)
			delete(p.fracAt, id)
			delete(p.fracIn, id)
			delete(p.tailMax, id)
		}
	}
	if len(snaps) == 0 {
		p.mu.Unlock()
		return ""
	}
	pick := snaps[0]
	for _, s := range snaps {
		if s.frac >= 0 {
			pick = s
			break
		}
	}
	nested := len(snaps) - 1
	eta := ""
	if pick.frac >= 0 {
		at, ok := p.fracAt[pick.l.id]
		if !ok {
			p.fracAt[pick.l.id], p.fracIn[pick.l.id] = time.Now(), pick.frac
		} else if el, moved := time.Since(at), pick.frac-p.fracIn[pick.l.id]; el >= time.Second && moved > 0.001 {
			eta = "~" + dmDuration(time.Duration(float64(el)*(1-pick.frac)/moved)) + " left"
		}
	}
	p.mu.Unlock()

	l := pick.l
	label := l.kind
	if l.line > 0 {
		label += fmt.Sprintf(" · line %d", l.line)
	}
	var detail []string
	switch {
	case l.measured:
		detail = append(detail, dmNum(l.cur)+" → "+dmNum(l.target))
	case l.total > 0:
		detail = append(detail, dmCount(l.laps)+" / "+dmCount(l.total))
	default:
		noun := "laps"
		switch l.kind {
		case "Explore":
			noun = "states"
		case "Unfold":
			noun = "elements"
		}
		detail = append(detail, dmCount(l.laps)+" "+noun)
	}
	if eta != "" {
		detail = append(detail, eta)
	}
	if nested > 0 {
		in := snaps[len(snaps)-1].l
		if in.id == l.id {
			in = snaps[0].l
		}
		detail = append(detail, "in "+in.kind)
	}
	tail := strings.Join(detail, " · ")

	// The line has to fit the terminal: one that wraps cannot be redrawn in
	// place. The bar gives way first, then the tail is cut.
	head := "  " + label + "  "
	room := p.width - 1 - dmWidth(head)
	if pick.frac < 0 {
		return head + dmFit(tail, room)
	}
	pct := fmt.Sprintf(" %3.0f%%  ", pick.frac*100)
	// The bar leaves room for the longest tail this loop's line has had, so it
	// does not shrink and grow as the estimate comes and goes.
	p.mu.Lock()
	if n := dmWidth(tail); n > p.tailMax[l.id] {
		p.tailMax[l.id] = n
	}
	reserve := p.tailMax[l.id]
	p.mu.Unlock()
	if reserve < 32 {
		reserve = 32 // room for the estimate, before it first appears
	}
	bw := room - dmWidth(pct) - reserve
	if bw > 30 {
		bw = 30
	}
	if bw < 8 {
		bw = 8
	}
	rest := room - bw - dmWidth(pct)
	return head + dmBar(pick.frac, bw) + pct + dmFit(tail, rest)
}

func dmTowards(start, cur, target float64) float64 {
	span := target - start
	if span == 0 {
		return 1
	}
	return math.Max(0, math.Min(1, (cur-start)/span))
}

// dmBar draws the filled part in the colours Bubble Tea's progress bar blends
// between, and the rest in a dim shade.
func dmBar(frac float64, width int) string {
	filled := int(math.Round(frac * float64(width)))
	var b strings.Builder
	color := os.Getenv("NO_COLOR") == ""
	for i := 0; i < filled; i++ {
		if color {
			t := 0.0
			if width > 1 {
				t = float64(i) / float64(width-1)
			}
			r := int(0x5A + t*float64(0xEE-0x5A))
			g := int(0x56 + t*float64(0x6F-0x56))
			bl := int(0xE0 + t*float64(0xF8-0xE0))
			fmt.Fprintf(&b, "\x1b[38;2;%d;%d;%dm█", r, g, bl)
		} else {
			b.WriteString("█")
		}
	}
	if color {
		b.WriteString("\x1b[38;2;96;96;96m")
	}
	b.WriteString(strings.Repeat("░", width-filled))
	if color {
		b.WriteString("\x1b[0m")
	}
	return b.String()
}

func dmWidth(s string) int { return len([]rune(s)) }

func dmFit(s string, n int) string {
	r := []rune(s)
	if n <= 0 {
		return ""
	}
	if len(r) > n {
		return string(r[:n-1]) + "…"
	}
	return s
}

func dmCount(n int64) string {
	s := fmt.Sprintf("%d", n)
	if n < 0 {
		return s
	}
	var b strings.Builder
	for i, c := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteRune(c)
	}
	return b.String()
}

func dmNum(f float64) string {
	if f == math.Trunc(f) && math.Abs(f) < 1e15 {
		return dmCount(int64(f))
	}
	return fmt.Sprintf("%.4g", f)
}

func dmDuration(d time.Duration) string {
	switch {
	case d < time.Minute:
		return fmt.Sprintf("%ds", int(d.Round(time.Second)/time.Second))
	case d < time.Hour:
		return fmt.Sprintf("%dm%02ds", int(d/time.Minute), int(d%time.Minute/time.Second))
	}
	return fmt.Sprintf("%dh%02dm", int(d/time.Hour), int(d%time.Hour/time.Minute))
}

// dmLoopEnter records that a loop has started. Without a display it returns
// nil, and every method of a nil *dmLoop does nothing.
func dmLoopEnter(kind string, line int, total int64) *dmLoop {
	p := dmProg
	if p == nil {
		return nil
	}
	p.mu.Lock()
	p.seq++
	l := &dmLoop{p: p, id: p.seq, kind: kind, line: line, total: total}
	p.stack = append(p.stack, l)
	p.mu.Unlock()
	// The first lap reports at once, so a While's progress is measured from
	// where it started rather than from where it was when the bar first
	// looked.
	l.want.Store(true)
	return l
}

// wants reports whether the display has asked for a reading since the last
// one.
func (l *dmLoop) wants() bool { return l != nil && l.want.Load() }

// next is called at the lap a loop was told to look at: it publishes the lap
// count if the display wants it, and returns the lap to look at next — about
// two milliseconds of laps ahead, going by how fast the loop has been going.
// With no display there is nothing to look at again.
func (l *dmLoop) next(n int64) int64 {
	if l == nil {
		return math.MaxInt64
	}
	if l.want.Load() {
		l.lap(n)
	}
	now := time.Now()
	if l.step == 0 {
		l.step = 1
	} else if laps, dt := n-l.lastN, now.Sub(l.lastT); laps > 0 && dt > 0 {
		s := int64(float64(laps) * float64(2*time.Millisecond) / float64(dt))
		// Grow no faster than eightfold a look, so a loop that slows down
		// part-way through is not left unwatched for long.
		l.step = max(1, min(s, l.step*8, 1<<24))
	}
	l.lastN, l.lastT = n, now
	return n + l.step
}

// lap publishes the lap count.
func (l *dmLoop) lap(n int64) {
	l.want.Store(false)
	l.p.mu.Lock()
	l.laps = n
	l.p.mu.Unlock()
}

// measure publishes a While condition's two sides along with the lap count.
func (l *dmLoop) measure(n int64, cur, target float64) {
	l.want.Store(false)
	l.p.mu.Lock()
	l.laps = n
	if !l.hasStart {
		l.start, l.hasStart = cur, true
	}
	l.cur, l.target, l.measured = cur, target, true
	l.p.mu.Unlock()
}

func (l *dmLoop) exit() {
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
}`

// declFailProgress is dmFail for a program with a progress bar: the bar comes
// down, and the program's output reaches the terminal, before the process
// exits. emit swaps it in for declFail once it knows the program has loops to
// show; it is otherwise identical.
const declFailProgress = `func dmFail(format string, args ...any) {
	dmProgressStop()
	fmt.Fprintf(os.Stderr, "domain: "+format+"\n", args...)
	os.Exit(1)
}`
