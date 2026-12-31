package main

import (
	"time"
)

// ---------------------------------------------------------------------------
// Matching + next-N runs (timezone-aware)
// ---------------------------------------------------------------------------

func (ce *CronExpr) field(k fieldKind) *fieldSet {
	for i := range ce.Fields {
		if ce.Fields[i].spec.kind == k {
			return &ce.Fields[i]
		}
	}
	return nil
}

func (fs *fieldSet) contains(v int) bool {
	if fs == nil || fs.any {
		return true
	}
	for _, x := range fs.values {
		if x == v {
			return true
		}
	}
	return false
}

// Matches reports whether t satisfies the expression.
func (ce *CronExpr) Matches(t time.Time) bool {
	if ce.Macro == "@reboot" {
		return false
	}
	if ce.HasSec {
		if !ce.field(fkSecond).contains(t.Second()) {
			return false
		}
	} else if t.Second() != 0 {
		// classic cron fires on second 0 of matching minutes
		return false
	}
	if !ce.field(fkMinute).contains(t.Minute()) {
		return false
	}
	if !ce.field(fkHour).contains(t.Hour()) {
		return false
	}
	if !ce.field(fkMonth).contains(int(t.Month())) {
		return false
	}
	dom := ce.field(fkDom)
	dow := ce.field(fkDow)
	domMatch := dom.contains(t.Day())
	dowMatch := dow.contains(int(t.Weekday()))
	// Standard cron: if either DOM or DOW is not '*', the OR rule applies.
	if !dom.any && !dow.any {
		return domMatch || dowMatch
	}
	return domMatch && dowMatch
}

// NextN returns the next n run times after `from` (exclusive), in loc.
func (ce *CronExpr) NextN(from time.Time, n int, loc *time.Location) []time.Time {
	if ce.Macro == "@reboot" || n <= 0 {
		return nil
	}
	t := from.In(loc)
	step := time.Minute
	if ce.HasSec {
		step = time.Second
	} else {
		// align to next whole minute
		t = t.Truncate(time.Minute).Add(time.Minute)
	}
	var out []time.Time
	// Safety bound: search up to 5 years of ticks.
	limit := t.Add(5 * 365 * 24 * time.Hour)
	for t.Before(limit) && len(out) < n {
		if ce.Matches(t) {
			out = append(out, t)
		}
		t = t.Add(step)
	}
	return out
}

// PrevN returns the previous n run times before `from`.
func (ce *CronExpr) PrevN(from time.Time, n int, loc *time.Location) []time.Time {
	if ce.Macro == "@reboot" || n <= 0 {
		return nil
	}
	t := from.In(loc)
	step := time.Minute
	if ce.HasSec {
		step = time.Second
	} else {
		t = t.Truncate(time.Minute)
	}
	t = t.Add(-step)
	var out []time.Time
	limit := t.Add(-5 * 365 * 24 * time.Hour)
	for t.After(limit) && len(out) < n {
		if ce.Matches(t) {
			out = append(out, t)
		}
		t = t.Add(-step)
	}
	return out
}
