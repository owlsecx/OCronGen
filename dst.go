package main

import (
	"fmt"
	"time"
)

// ---- DST analysis -------------------------------------------------------

func dstWarnings(ce *CronExpr, loc *time.Location, from time.Time) []string {
	if ce.Macro == "@reboot" {
		return []string{"@reboot is unaffected by daylight-saving changes."}
	}
	var out []string
	start := from.In(loc)
	end := start.AddDate(1, 0, 0)
	_, prevOff := start.Zone()
	hourF := ce.field(fkHour)
	for t := start; t.Before(end); t = t.Add(time.Hour) {
		_, off := t.Zone()
		if off == prevOff {
			continue
		}
		delta := (off - prevOff) / 3600
		if delta > 0 {
			out = append(out, t.Format("2006-01-02 15:04 MST")+": spring-forward — a wall-clock hour is skipped")
		} else {
			out = append(out, t.Format("2006-01-02 15:04 MST")+": fall-back — a wall-clock hour repeats")
		}
		switch {
		case hourF == nil || hourF.any:
			if delta > 0 {
				out = append(out, "  → every-hour schedule: one run is SKIPPED on this date.")
			} else {
				out = append(out, "  → every-hour schedule: one run fires TWICE on this date.")
			}
		default:
			wh := t.Hour()
			for _, h := range hourF.values {
				if absI(h-wh) <= 1 {
					if delta > 0 {
						out = append(out, fmt.Sprintf("  → runs near %02d:00 may be SKIPPED on this date.", h))
					} else {
						out = append(out, fmt.Sprintf("  → runs near %02d:00 may fire TWICE on this date.", h))
					}
				}
			}
		}
		prevOff = off
	}
	if len(out) == 0 {
		out = append(out, "No DST transitions affect "+loc.String()+" in the year after "+start.Format("2006-01-02")+".")
	}
	return out
}
