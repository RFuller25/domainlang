package ir

import (
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
)

// A value as JSON, for the `tojson` builtin. A Record is an object, a List is
// an array, and nothing has to be declared.

// ToJSON renders a value as JSON. t is its static type, or nil: a Record's
// fields are written in the order its type declares, as the compiled backend
// writes them, rather than the order this value happened to be built in (the
// two differ when an `if`'s arms build the same record in different orders).
func ToJSON(v Value, t *Type) (string, error) {
	var sb strings.Builder
	if err := writeJSON(&sb, v, t); err != nil {
		return "", err
	}
	return sb.String(), nil
}

// sub returns the type of t's i-th part for a value of kind k, or nil.
func sub(t *Type, k TypeKind, i int) *Type {
	if t == nil || t.Kind != k {
		return nil
	}
	if k == KTuple {
		if i < len(t.Elems) {
			return t.Elems[i]
		}
		return nil
	}
	return t.Elem
}

func writeJSON(sb *strings.Builder, v Value, t *Type) error {
	switch x := v.(type) {
	case nil:
		sb.WriteString("null")
	case bool:
		sb.WriteString(strconv.FormatBool(x))
	case int64:
		sb.WriteString(strconv.FormatInt(x, 10))
	case float64:
		if math.IsInf(x, 0) || math.IsNaN(x) {
			return fmt.Errorf("%s has no JSON form", FormatFloat(x))
		}
		sb.WriteString(FormatFloat(x))
	case string:
		writeJSONString(sb, x)
	case []Value:
		sb.WriteByte('[')
		for i, e := range x {
			if i > 0 {
				sb.WriteByte(',')
			}
			et := sub(t, KList, 0)
			if et == nil {
				et = sub(t, KTuple, i)
			}
			if err := writeJSON(sb, e, et); err != nil {
				return err
			}
		}
		sb.WriteByte(']')
	case *RecordValue:
		names, types := x.Fields, []*Type(nil)
		if t != nil && t.Kind == KRecord && len(t.Fields) == len(x.Fields) {
			names, types = make([]string, len(t.Fields)), make([]*Type, len(t.Fields))
			for i, f := range t.Fields {
				names[i], types[i] = f.Name, f.Type
			}
		}
		sb.WriteByte('{')
		for i, name := range names {
			if i > 0 {
				sb.WriteByte(',')
			}
			writeJSONString(sb, name)
			sb.WriteByte(':')
			val, _ := x.Get(name)
			var ft *Type
			if types != nil {
				ft = types[i]
			}
			if err := writeJSON(sb, val, ft); err != nil {
				return err
			}
		}
		sb.WriteByte('}')
	case *MapValue:
		// A Map is an object, which means its keys must be strings — so an
		// Int-keyed map is written with its keys rendered, the way it already
		// prints. Sorted, because a JSON object a server compares has to be
		// the same bytes for the same value.
		keys := x.Keys()
		rendered := make([]string, 0, len(keys))
		byKey := map[string]Value{}
		for _, k := range keys {
			s := FormatValue(k)
			rendered = append(rendered, s)
			byKey[s], _ = x.Get(k)
		}
		sort.Strings(rendered)
		sb.WriteByte('{')
		for i, k := range rendered {
			if i > 0 {
				sb.WriteByte(',')
			}
			writeJSONString(sb, k)
			sb.WriteByte(':')
			if err := writeJSON(sb, byKey[k], sub(t, KMap, 0)); err != nil {
				return err
			}
		}
		sb.WriteByte('}')
	case *SetValue:
		var lt *Type
		if et := sub(t, KSet, 0); et != nil {
			lt = List(et)
		}
		return writeJSON(sb, Value(x.Elems()), lt)
	default:
		return fmt.Errorf("%s has no JSON form", DescribeValue(v))
	}
	return nil
}

// writeJSONString quotes s for JSON the way the compiled dmJSONString does:
// quote, backslash, \n, \r and \t escaped, other control characters as
// \u00XX, and everything else (<, >, & included) written as it is.
func writeJSONString(sb *strings.Builder, s string) {
	const hex = "0123456789abcdef"
	sb.WriteByte('"')
	for _, r := range s {
		switch r {
		case '"':
			sb.WriteString(`\"`)
		case '\\':
			sb.WriteString(`\\`)
		case '\n':
			sb.WriteString(`\n`)
		case '\r':
			sb.WriteString(`\r`)
		case '\t':
			sb.WriteString(`\t`)
		default:
			if r < 0x20 {
				sb.WriteString(`\u00`)
				sb.WriteByte(hex[r>>4])
				sb.WriteByte(hex[r&0xf])
				continue
			}
			sb.WriteRune(r)
		}
	}
	sb.WriteByte('"')
}
