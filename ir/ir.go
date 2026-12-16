// Package ir defines the typed pipeline graph that the optimizer and the
// interpreter both consume, together with the runtime value and type models.
//
// In v0.1 the pipeline is a linear chain of resolved operations; the general
// dataflow graph is deferred to v0.2+.
package ir

import (
	"fmt"
	"io"
	"slices"
	"strings"

	"domain/token"
)

// ---------------------------------------------------------------------------
// Type model
// ---------------------------------------------------------------------------

// TypeKind is the kind of a Domain value type. v0.1 needs Int, Text and
// List<T>; v0.2 adds Tuple and Record (emitted by Match Pattern). Map, Set and
// Grid are added in their respective milestones.
type TypeKind int

const (
	KInt   TypeKind = iota
	KFloat          // 64-bit IEEE float; expression layer + reductions, not keyable
	KText
	KBool // result of comparisons / predicates in the expression layer
	KList
	KTuple  // fixed-arity, positional: (T1, T2, ...)
	KRecord // named fields: {a:Int, b:Int}
	KMap    // Map<K,V>, K in {Int, Text}
	KSet    // Set<T>, T in {Int, Text}
	KGrid   // Grid<T>
	KSparse // Sparse<T>: unbounded 2D plane with a default value (see SparseValue)
	KGraph  // Graph<K>: directed, Int-weighted adjacency over keyable nodes (see GraphValue)
	KView   // View: an opaque render tree — text, style and layout (see ViewValue)
)

// Field is one named member of a Record type.
type Field struct {
	Name string
	Type *Type
}

// Type is a (possibly nested) value type.
type Type struct {
	Kind   TypeKind
	Elem   *Type    // element type for List/Set/Grid, value type for Map
	Key    *Type    // key type when Kind == KMap
	Elems  []*Type  // element types when Kind == KTuple
	Fields []Field  // fields when Kind == KRecord
	Lin    *Lineage // the Lineage a KRecord was declared as, or nil
}

func Int() *Type   { return &Type{Kind: KInt} }
func Float() *Type { return &Type{Kind: KFloat} }
func Text() *Type  { return &Type{Kind: KText} }
func Bool() *Type  { return &Type{Kind: KBool} }
func List(elem *Type) *Type {
	return &Type{Kind: KList, Elem: elem}
}

// Tuple builds a fixed-arity positional type.
func Tuple(elems ...*Type) *Type {
	return &Type{Kind: KTuple, Elems: elems}
}

// Record builds a type with named fields, in declared order.
func Record(fields ...Field) *Type {
	return &Type{Kind: KRecord, Fields: fields}
}

// Map builds a Map<key, val> type.
func Map(key, val *Type) *Type {
	return &Type{Kind: KMap, Key: key, Elem: val}
}

// Set builds a Set<elem> type.
func Set(elem *Type) *Type {
	return &Type{Kind: KSet, Elem: elem}
}

// Grid builds a Grid<elem> type.
func Grid(elem *Type) *Type {
	return &Type{Kind: KGrid, Elem: elem}
}

// Sparse builds a Sparse<elem> type — the nested/sparse grid.
func Sparse(elem *Type) *Type {
	return &Type{Kind: KSparse, Elem: elem}
}

// View builds the View type: an opaque tree of text, style and layout, built
// by the render builtins and rendered by RenderViewPlain (and, in a terminal,
// with styling). It has no element type — a View is not a collection of
// anything — which is why this takes no parameter.
//
// It is deliberately opaque: not keyable, not orderable, not comparable, and
// no arithmetic. The alternative was styled Text, and then `length` of a
// styled string counts escape bytes, every layout builtin has to do
// display-width arithmetic on a value that lies about its own size, and the
// footgun is permanent. With a type of its own the question cannot be asked.
func View() *Type { return &Type{Kind: KView} }

// Graph builds a Graph<node> type: a directed, Int-weighted adjacency over
// keyable nodes. Elem is the *node* type — a graph has no separate element,
// and the edge weight is always Int (an unweighted graph is one whose weights
// are all 1), which is why this takes one parameter rather than two.
func Graph(node *Type) *Type {
	return &Type{Kind: KGraph, Elem: node}
}

func (t *Type) String() string {
	if t == nil {
		return "<none>"
	}
	switch t.Kind {
	case KInt:
		return "Int"
	case KFloat:
		return "Float"
	case KText:
		return "Text"
	case KBool:
		return "Bool"
	case KList:
		return "List<" + t.Elem.String() + ">"
	case KTuple:
		parts := make([]string, len(t.Elems))
		for i, e := range t.Elems {
			parts[i] = e.String()
		}
		return "(" + strings.Join(parts, ", ") + ")"
	case KRecord:
		if t.Lin != nil {
			return t.Lin.Name
		}
		parts := make([]string, len(t.Fields))
		for i, f := range t.Fields {
			parts[i] = f.Name + ":" + f.Type.String()
		}
		return "{" + strings.Join(parts, ", ") + "}"
	case KMap:
		return "Map<" + t.Key.String() + ", " + t.Elem.String() + ">"
	case KSet:
		return "Set<" + t.Elem.String() + ">"
	case KGrid:
		return "Grid<" + t.Elem.String() + ">"
	case KSparse:
		return "Sparse<" + t.Elem.String() + ">"
	case KGraph:
		return "Graph<" + t.Elem.String() + ">"
	case KView:
		return "View"
	default:
		return "<unknown>"
	}
}

// Equal reports whether two types are structurally identical. Records compare
// by field set (name → type), insensitive to declaration order; a Lineage is
// equal only to itself.
func (t *Type) Equal(o *Type) bool {
	if t == nil || o == nil {
		return t == o
	}
	if t.Kind != o.Kind {
		return false
	}
	switch t.Kind {
	case KList, KSet, KGrid, KSparse, KGraph:
		return t.Elem.Equal(o.Elem)
	case KMap:
		return t.Key.Equal(o.Key) && t.Elem.Equal(o.Elem)
	case KTuple:
		if len(t.Elems) != len(o.Elems) {
			return false
		}
		for i := range t.Elems {
			if !t.Elems[i].Equal(o.Elems[i]) {
				return false
			}
		}
		return true
	case KRecord:
		if t.Lin != nil || o.Lin != nil {
			return t.Lin == o.Lin
		}
		if len(t.Fields) != len(o.Fields) {
			return false
		}
		om := make(map[string]*Type, len(o.Fields))
		for _, f := range o.Fields {
			om[f.Name] = f.Type
		}
		for _, f := range t.Fields {
			ot, ok := om[f.Name]
			if !ok || !f.Type.Equal(ot) {
				return false
			}
		}
		return true
	default:
		return true
	}
}

// ---------------------------------------------------------------------------
// Value model
// ---------------------------------------------------------------------------

// Value is a runtime value. Concrete dynamic types are:
//
//	int64    for Int
//	string   for Text
//	bool     for boolean results inside expressions/vows
//	[]Value  for List<T>
type Value = any

// ---------------------------------------------------------------------------
// Execution context
// ---------------------------------------------------------------------------

// Context carries I/O for primitives that need it (input source, output sink),
// plus the named-value environment for Channels.
type Context struct {
	Stdin  io.Reader
	Stdout io.Writer
	// Stderr is the sink for `Reveal: stderr`. A mid-pipeline Reveal to
	// stderr is a debugging tool that does not disturb the program's answer —
	// or its golden test. Nil discards, exactly as a nil Stdout does: a
	// caller that captures only stdout must not find stderr output mixed into
	// it, or the two backends would disagree about what a program printed.
	Stderr   io.Writer
	BaseDir  string           // directory used to resolve relative input file paths
	Channels map[string]Value // values produced by Channel sub-pipelines
	// Release disables Binding Vows (they become passthroughs). It lives on
	// the Context rather than as a pipeline strip pass because vows nested
	// inside Channel and loop bodies are captured by their parents' Eval
	// closures, out of reach of node-list rewriting.
	Release bool
	// PartLabel is the label of the enclosing Part block, or "" at the top
	// level. A Part sets it around its body and restores it afterwards; Emit
	// reads it to prefix its output. It lives here for the same reason
	// Release does — the Emit node inside a Part body is reached through the
	// Part's Eval closure, so there is no node to rewrite.
	PartLabel string
	// Progress, when set, hears about loops while they run, so a host can say
	// how far a long one has got (ir/progress.go). nil — every run that is not
	// drawing a progress bar — costs each loop one nil check.
	Progress *Progress
	// Rand is the run's random stream, or nil when nothing asked for one.
	// It is seeded once per run, from a constant, so that a sequence is a
	// pure function of a seed somebody could write down. See ir/rand.go.
	Rand *Rand
	// Trace, when set, observes every node evaluation — see trace.go. nil
	// means untraced, which is one nil check per node.
	Trace Tracer
	// frames is the stack of enclosing sub-pipeline labels, maintained only
	// while tracing.
	frames []string
}

// Random is the run's stream, made on first use. A program that never asks
// for a random value never has one, and one that does gets a stream seeded
// from the context — so the seed is decided by whoever started the run rather
// than by whichever expression happened to draw first.
func (c *Context) Random() *Rand {
	if c.Rand == nil {
		c.Rand = NewRand(DefaultSeed)
	}
	return c.Rand
}

// LabelledOutput renders a value for Reveal under the given Part label. A
// single-line value goes on the label's own line; a multi-line one (a grid, a
// sparse picture) starts on the line after, so the picture stays readable and
// column-aligned. An empty label renders the value alone.
//
// Both backends must agree byte for byte, so this is the one implementation of
// the rule: the interpreter calls it and codegen emits the same branch.
func LabelledOutput(label, rendered string) string {
	if label == "" {
		return rendered
	}
	if strings.Contains(rendered, "\n") {
		return "Part " + label + ":\n" + rendered
	}
	return "Part " + label + ": " + rendered
}

// SetChannel stores a named channel value, lazily creating the map.
func (c *Context) SetChannel(name string, v Value) {
	if c.Channels == nil {
		c.Channels = map[string]Value{}
	}
	c.Channels[name] = v
}

// Channel retrieves a named channel value.
func (c *Context) Channel(name string) (Value, bool) {
	v, ok := c.Channels[name]
	return v, ok
}

// ---------------------------------------------------------------------------
// IR nodes
// ---------------------------------------------------------------------------

// Node is a resolved operation in the pipeline. Eval is the interpreter
// implementation, closing over the node's parsed arguments. Meta retains the
// structured arguments so the optimizer can pattern-match across nodes.
type Node struct {
	Prim      string // primitive id, e.g. "Split", "Sort", "SelectTopK", "PartialSelect"
	In        *Type  // expected input type (nil for a source node)
	Out       *Type  // produced output type
	Display   string // human-readable description (for --explain)
	Swappable bool   // true for Domain Expansion operations the optimizer may rewrite
	Meta      map[string]any
	Pos       token.Position
	Eval      func(ctx *Context, in Value) (Value, error)
}

// MeasureFn resolves a *measured* argument — one written as a lambda over the
// current value rather than as a literal (see prims/measure.go) — against the
// value flowing into its node, bound check included, so a caller gets the same
// number and the same error the primitive itself would.
//
// A node carrying one keeps it in Meta beside the lambda: the lambda is what
// the compiler compiles, and this is what the interpreter runs. It exists as a
// closure rather than as a call back into prims because the optimizer must be
// able to move a measured argument onto a fused node, and prims' own internal
// tests import the optimizer — so the dependency can only point one way.
type MeasureFn func(Value) (int64, error)

// MetaForeign marks a node whose Pos belongs to a source other than the
// program file — the embedded prelude, or an imported library. Inlining copies
// a Shikigami's body into the caller's pipeline carrying the *definition's*
// positions, and token.Position holds no file, so without this marker a tool
// that maps nodes back to source lines would point confidently at the wrong
// line of the user's program. The value names the source, for display.
const MetaForeign = "foreign"

// Foreign reports the source a node's position belongs to, when that source is
// not the program file. Anything resolving Pos against the user's source has to
// ask this first.
func (n *Node) Foreign() (string, bool) {
	if n == nil || n.Meta == nil {
		return "", false
	}
	s, ok := n.Meta[MetaForeign].(string)
	return s, ok && s != ""
}

// Pipeline is the linear chain of resolved nodes.
type Pipeline struct {
	Nodes []*Node
	// Scope is the name of the `Innate Domain` the program declared, or the
	// default one's name. It rides on the pipeline for the same reason
	// Globals does: resolving and running are not paired, and a run has to be
	// hosted by the scope of the program it is actually running rather than
	// by whatever was resolved most recently in this process.
	Scope string
	// Globals is how many `Cursed Object` slots the program declares, which is
	// the size of the array a run needs (eval.ResetGlobals).
	//
	// It rides on the pipeline rather than being set on the eval package when
	// the program is resolved, because resolving and running are not paired:
	// the language server and the REPL resolve one program while another is
	// still running, and their slot numbering has nothing to do with each
	// other. Tying the count to the pipeline means a run always sizes its
	// array from the program it is actually running.
	Globals int
}

// RuntimeError is an error raised while interpreting a node; it carries the
// pipeline stage so users can see where reality diverged.
type RuntimeError struct {
	Prim string
	Pos  token.Position
	Msg  string
}

// Error renders the failure as "position: message (in stage)".
//
// A message that runs to several lines — a foreign block reporting the
// traceback or compile error its runtime produced — keeps the stage tag on the
// *first* line, where it belongs, rather than letting it dangle after the last
// line of somebody else's output. Single-line messages, which is every other
// primitive, render exactly as they always did.
func (e *RuntimeError) Error() string {
	if head, rest, multiline := strings.Cut(e.Msg, "\n"); multiline {
		return fmt.Sprintf("%s: %s (in %s)\n%s", e.Pos, head, e.Prim, rest)
	}
	return fmt.Sprintf("%s: %s (in %s)", e.Pos, e.Msg, e.Prim)
}

// OwnedFields is the Meta key under which a loop node carries the state fields
// its body updates in place, as projection paths — "" for the whole state, "1"
// for item(s, 1), "1.0" for item(item(s, 1), 0).
//
// The optimizer's linear-accumulator pass writes it; both backends read it to
// decide what the copy on entry has to cover. It lives here rather than in
// either of them because it is a fact recorded on the node, and because prims
// cannot import the optimizer — the optimizer's own tests import prims.
//
// A node without the key has not been through the pass, and owning everything
// is the reading that is never wrong.
const OwnedFields = "inplace_owned_fields"

// OwnsEverything is the path naming the accumulator itself, which asks the
// backends to copy the whole state.
const OwnsEverything = ""

// OwnedFieldSet reads the state paths the optimizer said a marked update
// writes through, from a loop node's Meta. A loop that has not been through
// the pass has no entry, and owning everything is the reading that is never
// wrong.
func OwnedFieldSet(meta map[string]any) map[string]bool {
	paths, ok := meta[OwnedFields].([]string)
	if !ok {
		return map[string]bool{OwnsEverything: true}
	}
	out := make(map[string]bool, len(paths))
	for _, p := range paths {
		out[p] = true
	}
	return out
}

// NeedsOwn reports whether the storage at path has to be copied: because a
// marked update writes it, writes something inside it, or writes a container it
// sits in.
func NeedsOwn(path string, owned map[string]bool) bool {
	for w := range owned {
		if w == path || pathAncestor(w, path) || pathAncestor(path, w) {
			return true
		}
	}
	return false
}

// pathAncestor reports whether a is a strict ancestor of b. The root path is an
// ancestor of everything, which is the case a plain HasPrefix gets wrong: the
// root is "", so "" + "." is "." and no real path begins with a dot.
func pathAncestor(a, b string) bool {
	if a == b {
		return false
	}
	if a == OwnsEverything {
		return true
	}
	return strings.HasPrefix(b, a+".")
}

// ListKeyable reports whether t can be a *transient* key — the hash key a
// primitive builds internally to recognise a value it has already seen: Int,
// Text, and Lists, Tuples and Records built from them to any depth. Find
// Cycle, Unique and the Explore family accept these. Map keys and Set elements
// are narrower (no Lists): those are values the program holds and renders, and
// the compiled collections index by a Go map key, which a slice cannot be (the
// compiler hashes a list through an injective byte encoding wherever the key
// stays inside the primitive — codegen/keyfn.go — and has no representation
// for a list that has to be handed back out of a collection).
//
// Float stays out, so does List<Float>. The runtime side is KeyOf; its
// encoding length-prefixes every list, so [1,2] and [[1,2]] and (1,2) cannot
// collide.
func ListKeyable(t *Type) bool {
	return t != nil && !t.Reaches(func(t *Type) bool {
		return t.Kind != KInt && t.Kind != KText && t.Kind != KList && t.Kind != KTuple && t.Kind != KRecord
	})
}

// ContainsList reports whether a List occurs in t, itself or through Tuples
// and Records (not inside another collection).
func ContainsList(t *Type) bool {
	return t.Reaches(func(t *Type) bool { return t.Kind == KList }, KMap, KSet, KGrid, KSparse, KGraph)
}

// Path is the Lineages a walk over a Type is inside. A Lineage may hold
// itself through a List, Set or Map (`Trait kids: List<Tree>`), so its Type
// is a graph with a cycle, and every walk that follows a Record's Fields
// carries a Path and stops at a Lineage it is already inside: whatever that
// Lineage contributes, the walk is already finding out.
type Path []*Lineage

// Holds reports whether t is a Lineage the walk is already inside.
func (p Path) Holds(t *Type) bool { return t.Lin != nil && slices.Contains(p, t.Lin) }

// With is p entering t, which a walk passes to t's Fields.
func (p Path) With(t *Type) Path {
	if t.Lin == nil {
		return p
	}
	return append(p[:len(p):len(p)], t.Lin)
}

// Reaches reports whether any type in t's structure satisfies is, looking
// through every element, key, member and Field, and stopping short of the
// kinds in skip (whose elements it does not enter).
func (t *Type) Reaches(is func(*Type) bool, skip ...TypeKind) bool {
	return t.reaches(is, skip, nil)
}

func (t *Type) reaches(is func(*Type) bool, skip []TypeKind, in Path) bool {
	if t == nil || in.Holds(t) {
		return false
	}
	if is(t) {
		return true
	}
	if slices.Contains(skip, t.Kind) {
		return false
	}
	in = in.With(t)
	for _, f := range t.Fields {
		if f.Type.reaches(is, skip, in) {
			return true
		}
	}
	for _, e := range t.Elems {
		if e.reaches(is, skip, in) {
			return true
		}
	}
	return t.Key.reaches(is, skip, in) || t.Elem.reaches(is, skip, in)
}
