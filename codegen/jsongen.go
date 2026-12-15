// A value as JSON, compiled: the `tojson` builtin, mirroring ir/json.go. A
// writer is interned per type.
package codegen

import (
	"fmt"

	"domain/ir"
)

// jsonFunc interns a JSON writer for a type, mirroring ir.ToJSON's rules: a
// Record is an object in declared field order, a List is an array, a Map is an
// object whose keys are rendered and sorted.
func (g *gen) jsonFunc(t *ir.Type) string {
	key := "json:" + canonicalKey(t)
	if name, ok := g.fmtFns[key]; ok {
		return name
	}
	name := fmt.Sprintf("dmJSON%d", len(g.fmtFns)+1)
	g.fmtFns[key] = name
	goT := g.goType(t)
	g.helper("dmJSONString", declJSONString, "strconv")
	body := g.jsonBody(t, "v")
	g.imp("strings")
	g.decls = append(g.decls, fmt.Sprintf(`func %s(v %s) string {
	var sb strings.Builder
%s
	return sb.String()
}`, name, goT, body))
	return name
}

// jsonBody emits the statements that write expr into sb.
func (g *gen) jsonBody(t *ir.Type, expr string) string {
	if t == nil {
		panic(failf("a value of unknown type has no JSON form"))
	}
	switch t.Kind {
	case ir.KInt:
		g.imp("strconv")
		return "\tsb.WriteString(strconv.FormatInt(" + expr + ", 10))"
	case ir.KFloat:
		g.helper("dmFmtFloat", declFmtFloat, "strconv")
		return "\tsb.WriteString(dmFmtFloat(" + expr + "))"
	case ir.KBool:
		g.imp("strconv")
		return "\tsb.WriteString(strconv.FormatBool(" + expr + "))"
	case ir.KText:
		return "\tsb.WriteString(dmJSONString(" + expr + "))"
	case ir.KList, ir.KSet:
		elem := t.Elem
		fn := g.jsonFunc(elem)
		items := expr
		if t.Kind == ir.KSet {
			items = expr + ".items()"
		}
		return fmt.Sprintf(`	sb.WriteByte('[')
	for i, e := range %s {
		if i > 0 {
			sb.WriteByte(',')
		}
		sb.WriteString(%s(e))
	}
	sb.WriteByte(']')`, items, fn)
	case ir.KTuple:
		var out string
		out = "\tsb.WriteByte('[')\n"
		for i, e := range t.Elems {
			fn := g.jsonFunc(e)
			if i > 0 {
				out += "\tsb.WriteByte(',')\n"
			}
			out += fmt.Sprintf("\tsb.WriteString(%s(%s.F%d))\n", fn, expr, i)
		}
		// A tuple is a JSON array, so it closes with a bracket. It read ']'
		// as '}' until a game decoded one back, which nothing did while the
		// scope was refused whole.
		return out + "\tsb.WriteByte(']')"
	case ir.KMap:
		// A Map is an object, which means its keys must be strings — so an
		// Int-keyed map is written with its keys rendered, the way it already
		// prints. Sorted, because a JSON object a server compares has to be
		// the same bytes for the same value. (ir/json.go says the same.)
		keyFmt := g.scalarFmt("k", t.Key)
		valFn := g.jsonFunc(t.Elem)
		g.imp("sort")
		return fmt.Sprintf(`	names := make([]string, 0, len(%[1]s.keys))
	byName := map[string]string{}
	for i, k := range %[1]s.keys {
		name := %[2]s
		names = append(names, name)
		byName[name] = %[3]s(%[1]s.vs[i])
	}
	sort.Strings(names)
	sb.WriteByte('{')
	for i, name := range names {
		if i > 0 {
			sb.WriteByte(',')
		}
		sb.WriteString(dmJSONString(name))
		sb.WriteByte(':')
		sb.WriteString(byName[name])
	}
	sb.WriteByte('}')`, expr, keyFmt, valFn)
	case ir.KRecord:
		var out string
		out = "\tsb.WriteByte('{')\n"
		for i, f := range t.Fields {
			fn := g.jsonFunc(f.Type)
			if i > 0 {
				out += "\tsb.WriteByte(',')\n"
			}
			out += fmt.Sprintf("\tsb.WriteString(dmJSONString(%q))\n\tsb.WriteByte(':')\n", f.Name)
			out += fmt.Sprintf("\tsb.WriteString(%s(%s.%s))\n", fn, expr, fieldName(f.Name))
		}
		return out + "\tsb.WriteByte('}')"
	}
	panic(failf("%s has no JSON form", t))
}

// declJSONString quotes a string the way encoding/json does. strconv.Quote is
// Go's escaping, not JSON's, and the two differ — so this is the small subset
// that matters rather than a call to a package the emitted program would
// otherwise not need.
const declJSONString = `func dmJSONString(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch r {
		case '"':
			b.WriteString(` + "`" + `\"` + "`" + `)
		case '\\':
			b.WriteString(` + "`" + `\\` + "`" + `)
		case '\n':
			b.WriteString(` + "`" + `\n` + "`" + `)
		case '\r':
			b.WriteString(` + "`" + `\r` + "`" + `)
		case '\t':
			b.WriteString(` + "`" + `\t` + "`" + `)
		default:
			if r < 0x20 {
				b.WriteString("\\u")
				const hex = "0123456789abcdef"
				b.WriteByte('0')
				b.WriteByte('0')
				b.WriteByte(hex[(r>>4)&0xf])
				b.WriteByte(hex[r&0xf])
				continue
			}
			b.WriteRune(r)
		}
	}
	b.WriteByte('"')
	return b.String()
}`
