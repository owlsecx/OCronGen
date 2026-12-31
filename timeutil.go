package main

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// ============================================================================
//  Part 7 — OWL enhancements: scheduler converters, range counting, point-in-
//  time checks, lint/normalise, DST-transition analysis, and command auditing.
// ============================================================================

// rawField returns the original token for a field kind, or def if absent.
func rawField(ce *CronExpr, k fieldKind, def string) string {
	if f := ce.field(k); f != nil && f.raw != "" {
		return f.raw
	}
	return def
}

// standard5 returns the classic 5-field expression (expanding @macros).
func standard5(ce *CronExpr) string {
	if ce.Macro != "" {
		if v, ok := macros[ce.Macro]; ok && v != "@reboot" {
			return v
		}
	}
	return strings.Join([]string{
		rawField(ce, fkMinute, "*"), rawField(ce, fkHour, "*"),
		rawField(ce, fkDom, "*"), rawField(ce, fkMonth, "*"), rawField(ce, fkDow, "*"),
	}, " ")
}

// humanDuration renders a duration as "1d 2h 3m 4s" (largest non-zero units).
func humanDuration(d time.Duration) string {
	if d < 0 {
		d = -d
	}
	d = d.Round(time.Second)
	days := int(d / (24 * time.Hour))
	d -= time.Duration(days) * 24 * time.Hour
	h := int(d / time.Hour)
	d -= time.Duration(h) * time.Hour
	m := int(d / time.Minute)
	d -= time.Duration(m) * time.Minute
	s := int(d / time.Second)
	var p []string
	if days > 0 {
		p = append(p, strconv.Itoa(days)+"d")
	}
	if h > 0 {
		p = append(p, strconv.Itoa(h)+"h")
	}
	if m > 0 {
		p = append(p, strconv.Itoa(m)+"m")
	}
	if s > 0 || len(p) == 0 {
		p = append(p, strconv.Itoa(s)+"s")
	}
	return strings.Join(p, " ")
}

// parseFlexTime accepts RFC3339 or common date/time layouts in local time.
func parseFlexTime(s string) (time.Time, error) {
	s = strings.TrimSpace(s)
	layouts := []string{time.RFC3339, "2006-01-02 15:04:05", "2006-01-02 15:04", "2006-01-02"}
	for _, l := range layouts {
		if t, err := time.ParseInLocation(l, s, time.Local); err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("unrecognized time %q (use YYYY-MM-DD[ HH:MM] or RFC3339)", s)
}

// countRuns counts firings in [from,to]; capped guards against runaway scans.
func countRuns(ce *CronExpr, from, to time.Time, loc *time.Location) (int, bool) {
	if ce.Macro == "@reboot" {
		return 0, false
	}
	if to.Before(from) {
		from, to = to, from
	}
	step := time.Minute
	if ce.HasSec {
		step = time.Second
	}
	t := from.In(loc)
	if !ce.HasSec {
		t = t.Truncate(time.Minute)
	}
	const maxIter = 6000000
	cnt, it := 0, 0
	for !t.After(to) {
		if it > maxIter {
			return cnt, true
		}
		if ce.Matches(t) {
			cnt++
		}
		t = t.Add(step)
		it++
	}
	return cnt, false
}
