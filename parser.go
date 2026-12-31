package main

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// ============================================================================
//  OCronGen — professional cron expression builder, validator, explainer,
//  next-N run calculator (with timezones), @macro expansion, anomaly checks,
//  and schedule risk grading. Supports standard 5-field and extended 6-field
//  (with seconds) expressions plus Quartz specials (L, W, #) when enabled.
// ============================================================================

type fieldKind int

const (
	fkSecond fieldKind = iota
	fkMinute
	fkHour
	fkDom // day of month
	fkMonth
	fkDow // day of week
)

type fieldSpec struct {
	kind     fieldKind
	name     string
	min, max int
	names    map[string]int
}

var (
	monthNames = map[string]int{"JAN": 1, "FEB": 2, "MAR": 3, "APR": 4, "MAY": 5, "JUN": 6, "JUL": 7, "AUG": 8, "SEP": 9, "OCT": 10, "NOV": 11, "DEC": 12}
	dowNames   = map[string]int{"SUN": 0, "MON": 1, "TUE": 2, "WED": 3, "THU": 4, "FRI": 5, "SAT": 6}
)

func specs5() []fieldSpec {
	return []fieldSpec{
		{fkMinute, "minute", 0, 59, nil},
		{fkHour, "hour", 0, 23, nil},
		{fkDom, "day-of-month", 1, 31, nil},
		{fkMonth, "month", 1, 12, monthNames},
		{fkDow, "day-of-week", 0, 7, dowNames}, // 7==0==Sunday
	}
}
func specs6() []fieldSpec {
	return append([]fieldSpec{{fkSecond, "second", 0, 59, nil}}, specs5()...)
}

// CronExpr is a parsed expression.
type CronExpr struct {
	Raw      string
	Fields   []fieldSet // ordered: [sec?] min hour dom month dow
	HasSec   bool
	Macro    string
	Warnings []string
}

type fieldSet struct {
	spec     fieldSpec
	raw      string
	values   []int // expanded discrete values
	any      bool  // true if *
	hash     int   // Quartz #: N#K  (Nth weekday K of month); -1 unused
	last     bool  // Quartz L
	nearestW bool  // Quartz W (nearest weekday)
}

var macros = map[string]string{
	"@yearly":   "0 0 1 1 *",
	"@annually": "0 0 1 1 *",
	"@monthly":  "0 0 1 * *",
	"@weekly":   "0 0 * * 0",
	"@daily":    "0 0 * * *",
	"@midnight": "0 0 * * *",
	"@hourly":   "0 * * * *",
	"@reboot":   "@reboot", // special sentinel
}

func expandMacro(s string) (string, string, bool) {
	key := strings.ToLower(strings.TrimSpace(s))
	if v, ok := macros[key]; ok {
		return v, key, true
	}
	return s, "", false
}

// ParseCron parses a 5- or 6-field cron (or @macro). quartz enables L/W/#.
func ParseCron(expr string, quartz bool) (*CronExpr, error) {
	expr = strings.TrimSpace(expr)
	if expr == "" {
		return nil, fmt.Errorf("empty expression")
	}
	raw := expr
	expanded, macro, isMacro := expandMacro(expr)
	if isMacro && expanded == "@reboot" {
		return &CronExpr{Raw: raw, Macro: macro}, nil
	}
	expr = expanded
	parts := strings.Fields(expr)
	var specs []fieldSpec
	switch len(parts) {
	case 5:
		specs = specs5()
	case 6:
		specs = specs6()
	default:
		return nil, fmt.Errorf("expected 5 or 6 fields (got %d)", len(parts))
	}
	ce := &CronExpr{Raw: raw, HasSec: len(parts) == 6, Macro: macro}
	for i, p := range parts {
		fs, warns, err := parseField(p, specs[i], quartz)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", specs[i].name, err)
		}
		ce.Fields = append(ce.Fields, fs)
		ce.Warnings = append(ce.Warnings, warns...)
	}
	// day-of-week 7 -> 0 normalisation already done in parseField
	ce.Warnings = append(ce.Warnings, anomalyChecks(ce)...)
	return ce, nil
}

func parseField(raw string, spec fieldSpec, quartz bool) (fieldSet, []string, error) {
	fs := fieldSet{spec: spec, raw: raw, hash: -1}
	var warns []string
	if raw == "*" || raw == "?" {
		fs.any = true
		fs.values = rangeInts(spec.min, spec.max)
		if raw == "?" && !quartz {
			warns = append(warns, spec.name+": '?' is a Quartz/Spring special; treated as '*'")
		}
		return fs, warns, nil
	}
	// Quartz L / LW / nL / nW / n#k
	if quartz {
		up := strings.ToUpper(raw)
		if up == "L" {
			fs.last = true
			fs.values = []int{spec.max}
			return fs, warns, nil
		}
		if up == "LW" && spec.kind == fkDom {
			fs.last = true
			fs.nearestW = true
			fs.values = []int{spec.max}
			return fs, warns, nil
		}
		if strings.Contains(up, "#") && spec.kind == fkDow {
			parts := strings.SplitN(up, "#", 2)
			d, err1 := parseToken(parts[0], spec)
			k, err2 := strconv.Atoi(parts[1])
			if err1 != nil || err2 != nil || k < 1 || k > 5 {
				return fs, warns, fmt.Errorf("invalid # form %q", raw)
			}
			fs.hash = k
			fs.values = []int{d}
			return fs, warns, nil
		}
		if strings.HasSuffix(up, "W") && spec.kind == fkDom {
			n, err := strconv.Atoi(strings.TrimSuffix(up, "W"))
			if err != nil {
				return fs, warns, fmt.Errorf("invalid W form %q", raw)
			}
			fs.nearestW = true
			fs.values = []int{n}
			return fs, warns, nil
		}
		if strings.HasSuffix(up, "L") && (spec.kind == fkDom || spec.kind == fkDow) {
			n, err := parseToken(strings.TrimSuffix(up, "L"), spec)
			if err != nil {
				return fs, warns, err
			}
			fs.last = true
			fs.values = []int{n}
			return fs, warns, nil
		}
	}
	// comma-separated list of ranges/steps/singles
	seen := map[int]bool{}
	for _, part := range strings.Split(raw, ",") {
		vals, err := parsePart(part, spec)
		if err != nil {
			return fs, warns, err
		}
		for _, v := range vals {
			if !seen[v] {
				seen[v] = true
				fs.values = append(fs.values, v)
			}
		}
	}
	sort.Ints(fs.values)
	return fs, warns, nil
}

func parsePart(part string, spec fieldSpec) ([]int, error) {
	step := 1
	base := part
	if i := strings.IndexByte(part, '/'); i >= 0 {
		base = part[:i]
		s, err := strconv.Atoi(part[i+1:])
		if err != nil || s < 1 {
			return nil, fmt.Errorf("invalid step in %q", part)
		}
		step = s
	}
	var lo, hi int
	if base == "*" {
		lo, hi = spec.min, spec.max
	} else if i := strings.IndexByte(base, '-'); i >= 0 {
		a, err1 := parseToken(base[:i], spec)
		b, err2 := parseToken(base[i+1:], spec)
		if err1 != nil || err2 != nil {
			return nil, fmt.Errorf("invalid range %q", base)
		}
		if a > b {
			return nil, fmt.Errorf("range start > end in %q", base)
		}
		lo, hi = a, b
	} else {
		v, err := parseToken(base, spec)
		if err != nil {
			return nil, err
		}
		if step == 1 {
			return []int{v}, nil
		}
		lo, hi = v, spec.max
	}
	var out []int
	for v := lo; v <= hi; v += step {
		out = append(out, v)
	}
	return out, nil
}

func parseToken(tok string, spec fieldSpec) (int, error) {
	tok = strings.TrimSpace(tok)
	if tok == "" {
		return 0, fmt.Errorf("empty token")
	}
	if spec.names != nil {
		if v, ok := spec.names[strings.ToUpper(tok)]; ok {
			return v, nil
		}
	}
	v, err := strconv.Atoi(tok)
	if err != nil {
		return 0, fmt.Errorf("not a number or name: %q", tok)
	}
	// Dow: 7 == Sunday == 0
	if spec.kind == fkDow && v == 7 {
		v = 0
	}
	if v < spec.min || v > spec.max {
		if !(spec.kind == fkDow && v == 7) {
			return 0, fmt.Errorf("%d out of range [%d,%d]", v, spec.min, spec.max)
		}
	}
	return v, nil
}

func rangeInts(a, b int) []int {
	out := make([]int, 0, b-a+1)
	for i := a; i <= b; i++ {
		out = append(out, i)
	}
	return out
}
