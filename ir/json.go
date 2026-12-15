package ir

import (
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
)

// A value as JSON, for the `tojson` builtin. A Record is an object, a List is
// an array, and nothing has to be declared.

// ToJSON renders a value as JSON.
func ToJSON(v Value) (string, error) {
	var sb strings.Builder
	if err := writeJSON(&sb, v); err != nil {
		return "", err
	}
	return sb.String(), nil
}

func writeJSON(sb *strings.Builder, v Value) error {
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
			if err := writeJSON(sb, e); err != nil {
				return err
			}
		}
		sb.WriteByte(']')
	case *RecordValue:
		sb.WriteByte('{')
		for i, name := range x.Fields {
			if i > 0 {
				sb.WriteByte(',')
			}
			writeJSONString(sb, name)
			sb.WriteByte(':')
			val, _ := x.Get(name)
			if err := writeJSON(sb, val); err != nil {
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
			if err := writeJSON(sb, byKey[k]); err != nil {
				return err
			}
		}
		sb.WriteByte('}')
	case *SetValue:
		return writeJSON(sb, Value(x.Elems()))
	default:
		return fmt.Errorf("%s has no JSON form", DescribeValue(v))
	}
	return nil
}

func writeJSONString(sb *strings.Builder, s string) {
	b, _ := json.Marshal(s)
	sb.Write(b)
}
