package main

import (
	"fmt"
	"strconv"
	"strings"
)

// ---- linting + normalisation --------------------------------------------

func lintExpr(ce *CronExpr) []string {
	if ce.Macro == "@reboot" {
		return []string{"@reboot runs once at boot; nothing to lint."}
	}
	var out []string
	for i := range ce.Fields {
		f := &ce.Fields[i]
		if f.any || f.last || f.hash > 0 || f.nearestW {
			continue
		}
		full := f.spec.max - f.spec.min + 1
		if len(f.values) == full && f.raw != "*" {
			out = append(out, fmt.Sprintf("%s: '%s' covers the whole range — use '*'.", f.spec.name, f.raw))
		}
		if step, ok := detectStep(f.values, f.spec.min, f.spec.max); ok && step > 1 && strings.Contains(f.raw, ",") {
			out = append(out, fmt.Sprintf("%s: '%s' is an even step — use '*/%d'.", f.spec.name, f.raw, step))
		}
	}
	dom, dow := ce.field(fkDom), ce.field(fkDow)
	if dom != nil && dow != nil && !dom.any && !dow.any {
		out = append(out, "day-of-month and day-of-week are both set — classic cron runs when EITHER matches (OR). Set one to '*' if you meant AND.")
	}
	if norm := normalizeExpr(ce); ce.Macro == "" && norm != strings.TrimSpace(ce.Raw) {
		out = append(out, "canonical form: "+norm)
	}
	if len(out) == 0 {
		out = append(out, "No suggestions — expression is already clean.")
	}
	return out
}

// collapseRanges turns a sorted value list into "1-3,7,9-11" form.
func collapseRanges(vals []int) string {
	if len(vals) == 0 {
		return "*"
	}
	var segs []string
	for i := 0; i < len(vals); {
		j := i
		for j+1 < len(vals) && vals[j+1] == vals[j]+1 {
			j++
		}
		switch {
		case j == i:
			segs = append(segs, strconv.Itoa(vals[i]))
		case j == i+1:
			segs = append(segs, strconv.Itoa(vals[i]), strconv.Itoa(vals[j]))
		default:
			segs = append(segs, fmt.Sprintf("%d-%d", vals[i], vals[j]))
		}
		i = j + 1
	}
	return strings.Join(segs, ",")
}

func normalizeField(f *fieldSet) string {
	if f.any {
		return "*"
	}
	if f.last || f.hash > 0 || f.nearestW || len(f.values) == 0 {
		return f.raw
	}
	if len(f.values) == f.spec.max-f.spec.min+1 {
		return "*"
	}
	if step, ok := detectStep(f.values, f.spec.min, f.spec.max); ok && step > 1 {
		if f.values[0] == f.spec.min && f.values[len(f.values)-1]+step > f.spec.max {
			return fmt.Sprintf("*/%d", step)
		}
		return fmt.Sprintf("%d-%d/%d", f.values[0], f.values[len(f.values)-1], step)
	}
	return collapseRanges(f.values)
}

func normalizeExpr(ce *CronExpr) string {
	if ce.Macro == "@reboot" {
		return "@reboot"
	}
	if ce.Macro != "" {
		if v, ok := macros[ce.Macro]; ok {
			if ce2, err := ParseCron(v, false); err == nil {
				return normalizeExpr(ce2)
			}
		}
	}
	var parts []string
	for i := range ce.Fields {
		parts = append(parts, normalizeField(&ce.Fields[i]))
	}
	return strings.Join(parts, " ")
}
