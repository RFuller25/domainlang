package ir

import (
	"strings"
	"unicode/utf8"
)

// The View value: an opaque tree of text and layout.
//
// A View is what a program builds when it is describing a picture rather than
// computing an answer — a panel, a board, a table. It is built by the render
// builtins (text, stack, beside, box, margin, align, fit, draw) and never by
// arithmetic: it is not keyable, not orderable, and not comparable, so a
// program cannot ask a question of it that its shape cannot answer.
//
// **Layout happens here, once.** LayoutView reduces the tree to a rectangle
// of text and RenderViewPlain prints it; codegen/viewgen.go mirrors the same
// arithmetic so a compiled program draws the same picture.
//
// **Width is counted in runes**, matching `length` on Text ("number of
// runes"). A display-width count would be better for CJK and emoji, and it is
// not available here — ir depends on nothing outside the standard library, and
// the alternative is two width functions that disagree.

// ViewKind is the shape of one node of a render tree.
type ViewKind int

const (
	VText   ViewKind = iota // a run of text; embedded newlines make several lines
	VStack                  // children stacked vertically, left-aligned
	VBeside                 // children side by side, top-aligned
	VBox                    // one child inside a drawn border
	VMargin                 // one child with W columns and H rows of space around it
	VAlign                  // one child placed in a W×H area
)

// ViewValue is one node of a render tree.
type ViewValue struct {
	Kind  ViewKind
	Text  string // VText
	W, H  int    // VMargin, VAlign
	Align string // VAlign: "left", "center", "right"
	Kids  []*ViewValue
}

// Constructors, one per builtin, so the builtins stay a thin layer over this.

func TextView(s string) *ViewValue { return &ViewValue{Kind: VText, Text: s} }

// BlankView is empty: no lines at all. It is what an empty stack renders as,
// and what a program uses to draw nothing in a slot.
func BlankView() *ViewValue { return &ViewValue{Kind: VText} }

func StackView(kids ...*ViewValue) *ViewValue  { return &ViewValue{Kind: VStack, Kids: kids} }
func BesideView(kids ...*ViewValue) *ViewValue { return &ViewValue{Kind: VBeside, Kids: kids} }
func BoxView(v *ViewValue) *ViewValue          { return &ViewValue{Kind: VBox, Kids: []*ViewValue{v}} }
func MarginView(v *ViewValue, w, h int) *ViewValue {
	return &ViewValue{Kind: VMargin, W: w, H: h, Kids: []*ViewValue{v}}
}
func AlignView(v *ViewValue, w, h int, how string) *ViewValue {
	return &ViewValue{Kind: VAlign, W: w, H: h, Align: how, Kids: []*ViewValue{v}}
}

// ---------------------------------------------------------------------------
// Layout
// ---------------------------------------------------------------------------

// ViewBlock is a laid-out View: rectangular, every line exactly W runes wide.
type ViewBlock struct {
	Lines []string
	W     int
}

// LayoutView reduces a render tree to a rectangle of text. It is the single
// implementation of the geometry: every renderer starts here.
func LayoutView(v *ViewValue) *ViewBlock {
	if v == nil {
		return &ViewBlock{}
	}
	switch v.Kind {
	case VText:
		return layoutText(v.Text)
	case VStack:
		return layoutStack(v.Kids)
	case VBeside:
		return layoutBeside(v.Kids)
	case VBox:
		return layoutBox(LayoutView(child(v)))
	case VMargin:
		return layoutMargin(LayoutView(child(v)), v.W, v.H)
	case VAlign:
		if v.Align == "fit" {
			return layoutFit(LayoutView(child(v)), v.W, v.H)
		}
		return layoutAlign(LayoutView(child(v)), v.W, v.H, v.Align)
	}
	return &ViewBlock{}
}

func child(v *ViewValue) *ViewValue {
	if len(v.Kids) == 0 {
		return nil
	}
	return v.Kids[0]
}

// layoutText splits on newlines and pads every line to the widest, so a block
// of text is a rectangle like everything else.
func layoutText(s string) *ViewBlock {
	if s == "" {
		return &ViewBlock{}
	}
	raw := strings.Split(s, "\n")
	w := 0
	for _, l := range raw {
		w = max(w, runeWidth(l))
	}
	b := &ViewBlock{W: w, Lines: make([]string, len(raw))}
	for i, l := range raw {
		b.Lines[i] = l + spaces(w-runeWidth(l))
	}
	return b
}

func layoutStack(kids []*ViewValue) *ViewBlock {
	blocks := make([]*ViewBlock, 0, len(kids))
	w := 0
	for _, k := range kids {
		b := LayoutView(k)
		blocks = append(blocks, b)
		w = max(w, b.W)
	}
	out := &ViewBlock{W: w}
	for _, b := range blocks {
		for _, line := range b.Lines {
			out.Lines = append(out.Lines, line+spaces(w-b.W))
		}
	}
	return out
}

func layoutBeside(kids []*ViewValue) *ViewBlock {
	blocks := make([]*ViewBlock, 0, len(kids))
	h, w := 0, 0
	for _, k := range kids {
		b := LayoutView(k)
		blocks = append(blocks, b)
		h = max(h, len(b.Lines))
		w += b.W
	}
	out := &ViewBlock{W: w, Lines: make([]string, h)}
	for row := range h {
		var line strings.Builder
		for _, b := range blocks {
			if row < len(b.Lines) {
				line.WriteString(b.Lines[row])
			} else {
				// A column shorter than its neighbours is blank below, not
				// absent: dropping the padding would slide every column to
				// its right leftwards on those rows.
				line.WriteString(spaces(b.W))
			}
		}
		out.Lines[row] = line.String()
	}
	return out
}

// Box-drawing characters, in one place so the two renderers cannot disagree.
const (
	boxTL, boxTR, boxBL, boxBR = "┌", "┐", "└", "┘"
	boxH, boxV                 = "─", "│"
)

func layoutBox(inner *ViewBlock) *ViewBlock {
	w := inner.W
	out := &ViewBlock{W: w + 2}
	out.Lines = append(out.Lines, boxTL+strings.Repeat(boxH, w)+boxTR)
	for _, line := range inner.Lines {
		out.Lines = append(out.Lines, boxV+line+boxV)
	}
	out.Lines = append(out.Lines, boxBL+strings.Repeat(boxH, w)+boxBR)
	return out
}

func layoutMargin(inner *ViewBlock, w, h int) *ViewBlock {
	w, h = max(w, 0), max(h, 0)
	total := inner.W + 2*w
	out := &ViewBlock{W: total}
	blank := spaces(total)
	for range h {
		out.Lines = append(out.Lines, blank)
	}
	for _, line := range inner.Lines {
		out.Lines = append(out.Lines, spaces(w)+line+spaces(w))
	}
	for range h {
		out.Lines = append(out.Lines, blank)
	}
	return out
}

// layoutAlign places a block in a w×h area. A block larger than the area is
// left as it is rather than clipped: losing part of a picture silently is
// worse than overflowing one, and `fit` is where clipping is asked for.
func layoutAlign(inner *ViewBlock, w, h int, how string) *ViewBlock {
	w, h = max(w, inner.W), max(h, len(inner.Lines))
	out := &ViewBlock{W: w}
	for _, line := range inner.Lines {
		gap := w - inner.W
		var lead, trail int
		switch how {
		case "right":
			lead, trail = gap, 0
		case "center":
			lead = gap / 2
			trail = gap - lead
		default:
			lead, trail = 0, gap
		}
		out.Lines = append(out.Lines, spaces(lead)+line+spaces(trail))
	}
	for len(out.Lines) < h {
		out.Lines = append(out.Lines, spaces(w))
	}
	return out
}

// layoutFit forces a block to exactly w×h: rows beyond h and columns beyond w
// are cut, and a block smaller than the area is padded with blank space at the
// right and bottom. It is the one layout that may lose part of a picture.
func layoutFit(inner *ViewBlock, w, h int) *ViewBlock {
	w, h = max(w, 0), max(h, 0)
	out := &ViewBlock{W: w}
	for i := range h {
		if i >= len(inner.Lines) {
			out.Lines = append(out.Lines, spaces(w))
			continue
		}
		line := inner.Lines[i]
		if n := runeWidth(line); n > w {
			line = string([]rune(line)[:w])
		}
		out.Lines = append(out.Lines, line+spaces(w-runeWidth(line)))
	}
	return out
}

// FitView clips or pads a block to exactly w×h. It is the one operation that
// may lose part of a picture, which is why it is asked for by name.
func FitView(v *ViewValue, w, h int) *ViewValue {
	return &ViewValue{Kind: VAlign, W: w, H: h, Align: "fit", Kids: []*ViewValue{v}}
}

// ---------------------------------------------------------------------------
// Rendering
// ---------------------------------------------------------------------------

// RenderViewPlain draws a View as text with no styling at all.
//
// Trailing spaces are trimmed from every line. They are invisible on a
// terminal and poisonous in a golden file, where an editor stripping them
// turns a passing test into a failing one for no reason a reader can see.
func RenderViewPlain(v *ViewValue) string {
	b := LayoutView(v)
	lines := make([]string, len(b.Lines))
	for i, line := range b.Lines {
		lines[i] = strings.TrimRight(line, " ")
	}
	return strings.Join(lines, "\n")
}

// ---------------------------------------------------------------------------
// helpers
// ---------------------------------------------------------------------------

func runeWidth(s string) int { return utf8.RuneCountInString(s) }

func spaces(n int) string {
	if n <= 0 {
		return ""
	}
	return strings.Repeat(" ", n)
}
