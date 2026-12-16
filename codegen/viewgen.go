// The View type, compiled.
//
// This mirrors ir/view.go into the emitted program, exactly as
// codegen/sparsegen.go mirrors ir/sparse.go. codegen generates its own
// runtime — an emitted binary depends on the standard library and not on this
// repository — so a type with an interpreter representation gets a second,
// independent implementation here, and the differential tests are what keep
// the two honest.
//
// The layout arithmetic is transliterated rather than re-derived. Where the
// two could drift, they would drift in geometry: a column landing one place
// over makes every later line differ and says nothing about which side is
// wrong.
package codegen

// declView is the render tree and its plain rendering, emitted whole. It is
// one declaration rather than several because every piece of it is reachable
// from any other: a program that builds a View at all needs the layout, and
// the layout needs every node kind.
const declView = `// Node kinds, matching ir.ViewKind.
const (
	dmVText = iota
	dmVStack
	dmVBeside
	dmVBox
	dmVMargin
	dmVAlign
)

type dmView struct {
	kind  int
	text  string
	w, h  int
	align string
	kids  []dmView
}

type dmViewBlock struct {
	lines []string
	w     int
}

func dmViewSpaces(n int) string {
	if n <= 0 {
		return ""
	}
	return strings.Repeat(" ", n)
}

func dmViewWidth(s string) int { return utf8.RuneCountInString(s) }

func dmViewChild(v dmView) dmViewBlock {
	if len(v.kids) == 0 {
		return dmViewBlock{}
	}
	return dmViewLayout(v.kids[0])
}

func dmViewLayout(v dmView) dmViewBlock {
	switch v.kind {
	case dmVText:
		return dmViewLayoutText(v.text)
	case dmVStack:
		return dmViewLayoutStack(v.kids)
	case dmVBeside:
		return dmViewLayoutBeside(v.kids)
	case dmVBox:
		return dmViewLayoutBox(dmViewChild(v))
	case dmVMargin:
		return dmViewLayoutMargin(dmViewChild(v), v.w, v.h)
	case dmVAlign:
		if v.align == "fit" {
			return dmViewLayoutFit(dmViewChild(v), v.w, v.h)
		}
		return dmViewLayoutAlign(dmViewChild(v), v.w, v.h, v.align)
	}
	return dmViewBlock{}
}

func dmViewLayoutText(s string) dmViewBlock {
	if s == "" {
		return dmViewBlock{}
	}
	raw := strings.Split(s, "\n")
	w := 0
	for _, l := range raw {
		if n := dmViewWidth(l); n > w {
			w = n
		}
	}
	b := dmViewBlock{w: w, lines: make([]string, len(raw))}
	for i, l := range raw {
		b.lines[i] = l + dmViewSpaces(w-dmViewWidth(l))
	}
	return b
}

func dmViewLayoutStack(kids []dmView) dmViewBlock {
	blocks := make([]dmViewBlock, 0, len(kids))
	w := 0
	for _, k := range kids {
		b := dmViewLayout(k)
		blocks = append(blocks, b)
		if b.w > w {
			w = b.w
		}
	}
	out := dmViewBlock{w: w}
	for _, b := range blocks {
		for _, line := range b.lines {
			out.lines = append(out.lines, line+dmViewSpaces(w-b.w))
		}
	}
	return out
}

func dmViewLayoutBeside(kids []dmView) dmViewBlock {
	blocks := make([]dmViewBlock, 0, len(kids))
	h, w := 0, 0
	for _, k := range kids {
		b := dmViewLayout(k)
		blocks = append(blocks, b)
		if len(b.lines) > h {
			h = len(b.lines)
		}
		w += b.w
	}
	out := dmViewBlock{w: w, lines: make([]string, h)}
	for row := 0; row < h; row++ {
		var line strings.Builder
		for _, b := range blocks {
			if row < len(b.lines) {
				line.WriteString(b.lines[row])
			} else {
				line.WriteString(dmViewSpaces(b.w))
			}
		}
		out.lines[row] = line.String()
	}
	return out
}

func dmViewLayoutBox(in dmViewBlock) dmViewBlock {
	w := in.w
	out := dmViewBlock{w: w + 2}
	out.lines = append(out.lines, "┌"+strings.Repeat("─", w)+"┐")
	for _, line := range in.lines {
		out.lines = append(out.lines, "│"+line+"│")
	}
	out.lines = append(out.lines, "└"+strings.Repeat("─", w)+"┘")
	return out
}

func dmViewLayoutMargin(in dmViewBlock, w, h int) dmViewBlock {
	if w < 0 {
		w = 0
	}
	if h < 0 {
		h = 0
	}
	total := in.w + 2*w
	out := dmViewBlock{w: total}
	blank := dmViewSpaces(total)
	for i := 0; i < h; i++ {
		out.lines = append(out.lines, blank)
	}
	for _, line := range in.lines {
		out.lines = append(out.lines, dmViewSpaces(w)+line+dmViewSpaces(w))
	}
	for i := 0; i < h; i++ {
		out.lines = append(out.lines, blank)
	}
	return out
}

func dmViewLayoutAlign(in dmViewBlock, w, h int, how string) dmViewBlock {
	if in.w > w {
		w = in.w
	}
	if len(in.lines) > h {
		h = len(in.lines)
	}
	out := dmViewBlock{w: w}
	for _, line := range in.lines {
		gap := w - in.w
		lead, trail := 0, gap
		switch how {
		case "right":
			lead, trail = gap, 0
		case "center":
			lead = gap / 2
			trail = gap - lead
		}
		out.lines = append(out.lines, dmViewSpaces(lead)+line+dmViewSpaces(trail))
	}
	for len(out.lines) < h {
		out.lines = append(out.lines, dmViewSpaces(w))
	}
	return out
}

func dmViewLayoutFit(in dmViewBlock, w, h int) dmViewBlock {
	if w < 0 {
		w = 0
	}
	if h < 0 {
		h = 0
	}
	out := dmViewBlock{w: w}
	for i := 0; i < h; i++ {
		if i >= len(in.lines) {
			out.lines = append(out.lines, dmViewSpaces(w))
			continue
		}
		line := in.lines[i]
		if dmViewWidth(line) > w {
			line = string([]rune(line)[:w])
		}
		out.lines = append(out.lines, line+dmViewSpaces(w-dmViewWidth(line)))
	}
	return out
}

func dmViewPlain(v dmView) string {
	b := dmViewLayout(v)
	lines := make([]string, len(b.lines))
	for i, line := range b.lines {
		lines[i] = strings.TrimRight(line, " ")
	}
	return strings.Join(lines, "\n")
}

func dmViewText(s string) dmView         { return dmView{kind: dmVText, text: s} }
func dmViewBlank() dmView                { return dmView{kind: dmVText} }
func dmViewStack(kids ...dmView) dmView  { return dmView{kind: dmVStack, kids: kids} }
func dmViewBeside(kids ...dmView) dmView { return dmView{kind: dmVBeside, kids: kids} }
func dmViewBox(v dmView) dmView          { return dmView{kind: dmVBox, kids: []dmView{v}} }
func dmViewMargin(v dmView, w, h int64) dmView {
	return dmView{kind: dmVMargin, w: int(w), h: int(h), kids: []dmView{v}}
}
func dmViewAlign(v dmView, w, h int64, how string) dmView {
	switch how {
	case "left", "center", "right":
	default:
		dmFail("align(): %q is not an alignment; use \"left\", \"center\" or \"right\"", how)
	}
	return dmView{kind: dmVAlign, w: int(w), h: int(h), align: how, kids: []dmView{v}}
}
func dmViewFit(v dmView, w, h int64) dmView {
	return dmView{kind: dmVAlign, w: int(w), h: int(h), align: "fit", kids: []dmView{v}}
}`
