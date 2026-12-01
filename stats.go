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

// toSystemdOnCalendar converts a simple cron to a systemd OnCalendar= string
// when the mapping is unambiguous; otherwise returns an explanation.
func toSystemdOnCalendar(ce *CronExpr) (string, string) {
	if ce.Macro == "@reboot" {
		return "", "Use a systemd oneshot with WantedBy=multi-user.target instead of @reboot."
	}
	if ce.HasSec {
		return "", "systemd OnCalendar has second precision via forms like *-*-* *:*:00; conversion skipped for dense second fields."
	}
	min := ce.field(fkMinute)
	hour := ce.field(fkHour)
	dom := ce.field(fkDom)
	mon := ce.field(fkMonth)
	dow := ce.field(fkDow)
	// only handle simple single-value / * cases cleanly
	single := func(fs *fieldSet) (string, bool) {
		if fs.any {
			return "*", true
		}
		if len(fs.values) == 1 {
			return strconv.Itoa(fs.values[0]), true
		}
		return "", false
	}
	mi, ok1 := single(min)
	ho, ok2 := single(hour)
	d, ok3 := single(dom)
	mo, ok4 := single(mon)
	if !(ok1 && ok2 && ok3 && ok4) {
		return "", "Expression uses lists/ranges/steps — write OnCalendar manually or split into multiple unit drop-ins."
	}
	dowPart := ""
	if !dow.any {
		if len(dow.values) == 1 {
			dowPart = dowName(dow.values[0])[:3] + " "
		} else {
			return "", "Multiple DOW values — use multiple OnCalendar= lines."
		}
	}
	// systemd: Dow YYYY-MM-DD HH:MM:SS
	cal := fmt.Sprintf("%s*-%s-%s %s:%s:00", dowPart, pad2(mo), pad2(d), pad2(ho), pad2(mi))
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
