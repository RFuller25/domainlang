package prims

import (
	"fmt"
	"slices"
	"strings"

	"domain/ast"
)

// `Innate Domain: <name>` — what kind of program this file is.
//
// A scope owns a vocabulary. `Advent of Code` is the default and the only one
// this build has; a program with no `Innate Domain:` line resolves against it.
//
// A scope only ever *adds*. Core is the whole vocabulary as it stands and no
// scope may take anything out of it, because what an operation phrase means —
// and which names a Shikigami may not be called — has to keep meaning what it
// meant. See RegistryFor.

// Scope is one Innate Domain.
type Scope struct {
	Name    string   // "Advent of Code"
	Aliases []string // other accepted spellings, matched case-insensitively
	Summary string   // one sentence, for docs and `domain --help`

	// Prims are the primitives this scope adds to Core, ordered
	// specific-matcher-first exactly as Core is.
	Prims []*Primitive
}

// adventOfCode is the default scope: everything the language had before
// scopes existed, and nothing else.
//
// Prims is empty on purpose. Splitting the registry into a core and an "AoC
// pack" would mean deciding that some primitive is unavailable somewhere, and
// there is nowhere for it to be unavailable — this is the only scope. Worse,
// Core is what inferPrimitive searches to resolve a bare phrase and what
// reservedMeaning searches to decide a Shikigami name is taken, so moving
// anything out of the set an existing program sees could only change what that
// program means. The split can be made later, in isolation, if some scope ever
// wants to refuse a primitive. Nothing does.
// It has no alias, and specifically not "AoC". `Innate Domain: aoc` is what
// every program written before scopes existed says, and it meant "import the
// aoc library". An alias matching it case-insensitively would make that line
// resolve as a scope declaration and drop the import in silence — a wrong
// answer rather than an error, on the one spelling most likely to appear.
// Without the alias it is an unknown Innate Domain, which is what sends the
// reader to the diagnostic that names `Inherited Technique:`.
var adventOfCode = &Scope{
	Name:    "Advent of Code",
	Summary: "Puzzle input in, answer out: the pipeline Domain was designed around.",
}

// Scopes is every registered Innate Domain, in the order they are offered to
// a user who asked for one that does not exist.
var Scopes = []*Scope{adventOfCode}

// DefaultScope is what a program with no `Innate Domain:` line resolves
// against.
var DefaultScope = adventOfCode

// ScopeNamed finds a scope by name or alias, case-insensitively — the names
// are prose ("Advent of Code"), and a user typing "advent of code" has not
// made a mistake worth a diagnostic.
func ScopeNamed(name string) (*Scope, bool) {
	name = strings.TrimSpace(name)
	for _, sc := range Scopes {
		if strings.EqualFold(sc.Name, name) {
			return sc, true
		}
		for _, a := range sc.Aliases {
			if strings.EqualFold(a, name) {
				return sc, true
			}
		}
	}
	return nil, false
}

// ScopeNames lists every registered scope's name, for an error that has to
// say what the choices are.
func ScopeNames() []string {
	out := make([]string, 0, len(Scopes))
	for _, sc := range Scopes {
		out = append(out, sc.Name)
	}
	return out
}

// ScopeSummary is a scope's name and one-line summary.
type ScopeSummary struct {
	Name    string
	Summary string
}

// ScopeSummaries is every scope's name and one-line summary, for a tool that
// offers the choice.
func ScopeSummaries() []ScopeSummary {
	out := make([]ScopeSummary, 0, len(Scopes))
	for _, sc := range Scopes {
		out = append(out, ScopeSummary{Name: sc.Name, Summary: sc.Summary})
	}
	return out
}

// RegistryFor returns the primitives a program in this scope resolves
// against: Core, then whatever the scope adds. A nil scope is the default,
// which adds nothing — so this returns a slice with Core's contents, in
// Core's order, and every question asked of the vocabulary in an ordinary
// program is answered exactly as it was before scopes existed.
func RegistryFor(sc *Scope) []*Primitive {
	if sc == nil || len(sc.Prims) == 0 {
		return Core
	}
	out := make([]*Primitive, 0, len(Core)+len(sc.Prims))
	// Scope primitives go first: a scope's vocabulary is the specific one,
	// and the registry is searched specific-matcher-first.
	out = append(out, sc.Prims...)
	return append(out, Core...)
}

// AllPrimitives returns every primitive in the language, across every scope,
// deduplicated and in registration order. It is for the tools that describe
// the language rather than resolve one program: the editor grammars, the
// reference index. Resolution uses RegistryFor.
func AllPrimitives() []*Primitive {
	out := slices.Clone(Core)
	seen := make(map[*Primitive]bool, len(Core))
	for _, p := range Core {
		seen[p] = true
	}
	for _, sc := range Scopes {
		for _, p := range sc.Prims {
			if !seen[p] {
				seen[p] = true
				out = append(out, p)
			}
		}
	}
	return out
}

// primInScopeOtherThan reports the first scope other than sc whose own
// primitives answer to this phrase — the difference between "no such
// operation" and "not in this Innate Domain", which is the more useful thing
// to be told.
func primInScopeOtherThan(sc *Scope, stmt *ast.Statement) (*Scope, *Primitive, bool) {
	for _, other := range Scopes {
		if other == sc {
			continue
		}
		for _, p := range other.Prims {
			if p.Keyword == stmt.Keyword && p.Match(stmt.Op) {
				return other, p, true
			}
		}
	}
	return nil, nil, false
}

// unknownScopeMessage explains an `Innate Domain:` naming something that is
// not a scope, and lists what is.
func unknownScopeMessage(name string) string {
	return fmt.Sprintf("unknown Innate Domain %q; the ones this build has are: %s",
		name, strings.Join(ScopeNames(), ", "))
}
