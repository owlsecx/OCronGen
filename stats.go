package main

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// ---------------------------------------------------------------------------
// Part 5 — inter-run duration stats, ASCII calendar heatmap, systemd
// OnCalendar conversion, and expression diff.
// ---------------------------------------------------------------------------

func interRunStats(ce *CronExpr, n int, loc *time.Location) []KV {
	runs := ce.NextN(time.Now(), n, loc)
	if len(runs) < 2 {
		return []KV{{"samples", strconv.Itoa(len(runs))}}
	}
	var gaps []time.Duration
	for i := 1; i < len(runs); i++ {
		gaps = append(gaps, runs[i].Sub(runs[i-1]))
	}
	minG, maxG, sum := gaps[0], gaps[0], time.Duration(0)
	for _, g := range gaps {
		if g < minG {
			minG = g
		}
		if g > maxG {
			maxG = g
		}
		sum += g
	}
	avg := sum / time.Duration(len(gaps))
	return []KV{
		{"samples", strconv.Itoa(len(gaps))},
		{"min_gap", minG.String()},
		{"avg_gap", avg.String()},
		{"max_gap", maxG.String()},
	}
}

// calendarHeatmap renders an ASCII month with run-count markers.
func calendarHeatmap(ce *CronExpr, year int, month time.Month, loc *time.Location) string {
	start := time.Date(year, month, 1, 0, 0, 0, 0, loc)
	end := start.AddDate(0, 1, 0)
	counts := map[int]int{}
	t := start
	step := time.Minute
	if ce.HasSec {
		step = time.Second
	}
	for t.Before(end) {
		if ce.Matches(t) {
			counts[t.Day()]++
		}
		t = t.Add(step)
	}
	var b strings.Builder
	b.WriteString(fmt.Sprintf("  %s %d  (timezone %s)\n", month.String(), year, loc.String()))
	b.WriteString("  Su Mo Tu We Th Fr Sa\n")
	// weekday of the 1st
	pad := int(start.Weekday())
	b.WriteString("  ")
	for i := 0; i < pad; i++ {
		b.WriteString("   ")
	}
	days := daysInMonth(int(month), year)
	for d := 1; d <= days; d++ {
		c := counts[d]
		cell := fmt.Sprintf("%2d", d)
		if c > 0 {
			glyphs := []rune(" ·‥∷▣") // blank · ‥ ∷ ▣
			if c >= 10 {
				cell = "##"
			} else {
				cell = fmt.Sprintf("%s%d", string(glyphs[minI(c, 4)]), d%10)
			}
		}
		b.WriteString(cell + " ")
		if (pad+d)%7 == 0 {
			b.WriteString("\n  ")
		}
	}
	b.WriteString("\n")
	b.WriteString("  legend: blank=0  ·=1 ‥=2 ∷=3 ▣=4+  ##=10+\n")
	return b.String()
}

// toSystemdOnCalendar writes the OnCalendar= values, one per line.
func toSystemdOnCalendar(ce *CronExpr) (string, string) {
	if ce.Macro == "@reboot" {
		return "", "Use a systemd oneshot with WantedBy=multi-user.target instead of @reboot."
	}
	list := func(k fieldKind, unset string) string {
		f := ce.field(k)
		if f == nil {
			return unset
		}
		if f.any {
			return "*"
		}
		var v []string
		for _, n := range f.values {
			v = append(v, pad2(strconv.Itoa(n)))
		}
		return strings.Join(v, ",")
	}
	if strings.ContainsAny(rawField(ce, fkDom, "*"), "LW") || strings.ContainsAny(rawField(ce, fkDow, "*"), "L#") {
		return "", "systemd has no form for L, W and # of Quartz."
	}
	clock := list(fkHour, "*") + ":" + list(fkMinute, "*") + ":" + list(fkSecond, "00")
	dom, month, dow := list(fkDom, "*"), list(fkMonth, "*"), ce.field(fkDow)
	days := ""
	if dow != nil && !dow.any {
		days = strings.Join(dayRuns(dow, func(d int) string { return dowName(d)[:3] }, ".."), ",") + " "
	}
	if days != "" && dom != "*" {
		return "*-" + month + "-" + dom + " " + clock + "\nOnCalendar=" + days + "*-" + month + "-* " + clock,
			"cron runs when the day of the month OR the day of the week fits: put both lines into the same [Timer]."
	}
	cal := days + "*-" + month + "-" + dom + " " + clock
	return cal, "Map to a systemd timer with OnCalendar=" + cal
}

func pad2(s string) string {
	if s == "*" {
		return "*"
	}
	if len(s) == 1 {
		return "0" + s
	}
	return s
}

// diffExprs compares two expressions field-by-field.
func diffExprs(a, b *CronExpr) []KV {
	var out []KV
	out = append(out, KV{"a", a.Raw}, KV{"b", b.Raw})
	out = append(out, KV{"a_explain", a.Explain()}, KV{"b_explain", b.Explain()})
	kinds := []fieldKind{fkMinute, fkHour, fkDom, fkMonth, fkDow}
	if a.HasSec || b.HasSec {
		kinds = append([]fieldKind{fkSecond}, kinds...)
	}
	for _, k := range kinds {
		fa, fb := a.field(k), b.field(k)
		ar, br := "*", "*"
		if fa != nil {
			ar = fa.raw
		}
		if fb != nil {
			br = fb.raw
		}
		name := "field"
		if fa != nil {
			name = fa.spec.name
		} else if fb != nil {
			name = fb.spec.name
		}
		mark := "="
		if ar != br {
			mark = "≠"
		}
		out = append(out, KV{name, fmt.Sprintf("%s  %s  %s", ar, mark, br)})
	}
	return out
}

func tuiGaps() {
	clear()
	banner()
	if lastExpr == nil {
		warnMsg("parse an expression first")
		pause()
		return
	}
	kvTable(interRunStats(lastExpr, 50, time.Local))
	pause()
}

func tuiHeatmap() {
	clear()
	banner()
	if lastExpr == nil {
		warnMsg("parse an expression first")
		pause()
		return
	}
	now := time.Now()
	fmt.Print(calendarHeatmap(lastExpr, now.Year(), now.Month(), time.Local))
	pause()
}

func tuiSystemd() {
	clear()
	banner()
	if lastExpr == nil {
		warnMsg("parse an expression first")
		pause()
		return
	}
	cal, note := toSystemdOnCalendar(lastExpr)
	if cal != "" {
		okMsg("OnCalendar=" + cal)
	}
	info(note)
	pause()
}

func tuiDiff() {
	clear()
	banner()
	a, e1 := ParseCron(prompt("expression A"), false)
	b, e2 := ParseCron(prompt("expression B"), false)
	if e1 != nil || e2 != nil {
		errMsg("parse error")
		pause()
		return
	}
	kvTable(diffExprs(a, b))
	pause()
}
