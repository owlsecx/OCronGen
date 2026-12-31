package main

import (
	"fmt"
	"strconv"
	"strings"
)

// ---------------------------------------------------------------------------
// Human explainer
// ---------------------------------------------------------------------------

func (ce *CronExpr) Explain() string {
	if ce.Macro == "@reboot" {
		return "Runs once at system boot/startup."
	}
	var parts []string
	if ce.HasSec {
		parts = append(parts, explainField(*ce.field(fkSecond), "second"))
	}
	parts = append(parts,
		explainField(*ce.field(fkMinute), "minute"),
		explainField(*ce.field(fkHour), "hour"),
	)
	dom := ce.field(fkDom)
	dow := ce.field(fkDow)
	if !dom.any && !dow.any {
		parts = append(parts, "on day-of-month "+listPhrase(dom.values)+" OR on "+dowPhrase(dow.values))
	} else {
		parts = append(parts, explainField(*dom, "day-of-month"))
		parts = append(parts, explainField(*dow, "day-of-week"))
	}
	parts = append(parts, explainField(*ce.field(fkMonth), "month"))
	return "Runs " + strings.Join(parts, ", ") + "."
}

func explainField(fs fieldSet, label string) string {
	if fs.any {
		return "every " + label
	}
	if fs.hash > 0 {
		return fmt.Sprintf("the %s %s of the month", ordinal(fs.hash), dowName(fs.values[0]))
	}
	if fs.last {
		if fs.spec.kind == fkDow {
			return "on the last " + dowName(fs.values[0]) + " of the month"
		}
		return "on the last day of the month"
	}
	if fs.nearestW {
		return fmt.Sprintf("on the weekday nearest to day %d", fs.values[0])
	}
	vals := fs.values
	// detect step pattern
	if step, ok := detectStep(vals, fs.spec.min, fs.spec.max); ok {
		if step == 1 {
			return "every " + label
		}
		return fmt.Sprintf("every %d %ss", step, label)
	}
	if label == "day-of-week" {
		return "on " + dowPhrase(vals)
	}
	if label == "month" {
		return "in " + monthPhrase(vals)
	}
	if label == "hour" {
		return "at " + hourPhrase(vals)
	}
	return "at " + label + " " + listPhrase(vals)
}

func detectStep(vals []int, lo, hi int) (int, bool) {
	if len(vals) < 2 {
		return 0, false
	}
	step := vals[1] - vals[0]
	if step < 1 {
		return 0, false
	}
	expect := []int{}
	for v := vals[0]; v <= hi; v += step {
		expect = append(expect, v)
	}
	if len(expect) != len(vals) {
		return 0, false
	}
	for i := range vals {
		if vals[i] != expect[i] {
			return 0, false
		}
	}
	return step, true
}

func listPhrase(vals []int) string {
	if len(vals) == 0 {
		return "(none)"
	}
	if len(vals) == 1 {
		return strconv.Itoa(vals[0])
	}
	if len(vals) <= 6 {
		ss := make([]string, len(vals))
		for i, v := range vals {
			ss[i] = strconv.Itoa(v)
		}
		return strings.Join(ss, ", ")
	}
	return fmt.Sprintf("%d, %d, … %d (%d values)", vals[0], vals[1], vals[len(vals)-1], len(vals))
}

func dowName(v int) string {
	names := []string{"Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday"}
	if v >= 0 && v <= 6 {
		return names[v]
	}
	return strconv.Itoa(v)
}
func dowPhrase(vals []int) string {
	ss := make([]string, len(vals))
	for i, v := range vals {
		ss[i] = dowName(v)
	}
	return strings.Join(ss, ", ")
}
func monthName(v int) string {
	names := []string{"", "January", "February", "March", "April", "May", "June", "July", "August", "September", "October", "November", "December"}
	if v >= 1 && v <= 12 {
		return names[v]
	}
	return strconv.Itoa(v)
}
func monthPhrase(vals []int) string {
	ss := make([]string, len(vals))
	for i, v := range vals {
		ss[i] = monthName(v)
	}
	return strings.Join(ss, ", ")
}
func hourPhrase(vals []int) string {
	ss := make([]string, len(vals))
	for i, v := range vals {
		ss[i] = fmt.Sprintf("%02d:00", v)
	}
	if len(ss) <= 6 {
		return strings.Join(ss, ", ")
	}
	return fmt.Sprintf("%s, %s, … %s (%d hours)", ss[0], ss[1], ss[len(ss)-1], len(ss))
}
func ordinal(n int) string {
	switch n {
	case 1:
		return "1st"
	case 2:
		return "2nd"
	case 3:
		return "3rd"
	default:
		return strconv.Itoa(n) + "th"
	}
}
