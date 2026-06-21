package hook

import (
	"fmt"
	"strconv"
	"strings"
)

func EvalCondition(cond *Condition, payload Payload) bool {
	if cond == nil {
		return true
	}
	if len(cond.Atoms) == 0 {
		return true
	}
	switch cond.Mode {
	case CombineAnyOf:
		for _, atom := range cond.Atoms {
			if atom.Matcher != nil && atom.Matcher.Match(GetByPath(payload, atom.Field)) {
				return true
			}
		}
		return false
	default:
		for _, atom := range cond.Atoms {
			if atom.Matcher == nil || !atom.Matcher.Match(GetByPath(payload, atom.Field)) {
				return false
			}
		}
		return true
	}
}

func GetByPath(payload Payload, path string) string {
	if strings.TrimSpace(path) == "" {
		return ""
	}
	var cur any = payload
	for _, part := range strings.Split(path, ".") {
		switch v := cur.(type) {
		case map[string]any:
			cur = v[part]
		case Payload:
			cur = v[part]
		default:
			return ""
		}
		if cur == nil {
			return ""
		}
	}
	return stringify(cur)
}

func stringify(v any) string {
	switch x := v.(type) {
	case string:
		return x
	case bool:
		return strconv.FormatBool(x)
	case int:
		return strconv.Itoa(x)
	case int64:
		return strconv.FormatInt(x, 10)
	case float64:
		return strconv.FormatFloat(x, 'f', -1, 64)
	default:
		return fmt.Sprint(x)
	}
}
