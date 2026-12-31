package main

import (
	"time"
)

// ---------------------------------------------------------------------------
// Anomaly / risk checks
// ---------------------------------------------------------------------------

func anomalyChecks(ce *CronExpr) []string {
	var w []string
	if ce.Macro == "@reboot" {
		return w
	}
	min := ce.field(fkMinute)
	hour := ce.field(fkHour)
	dom := ce.field(fkDom)
	dow := ce.field(fkDow)
	// every minute
	if min.any && hour.any {
		w = append(w, "fires every minute of every hour — very high frequency")
	} else if min.any {
		w = append(w, "fires every minute within matching hours")
	}
	// both DOM and DOW constrained (OR semantics surprise)
	if !dom.any && !dow.any {
		w = append(w, "both day-of-month and day-of-week are constrained; cron ORs them (runs if either matches)")
	}
	// impossible DOM/month combos
	month := ce.field(fkMonth)
	if !dom.any && !month.any {
		ok := false
		for _, m := range month.values {
			dim := daysInMonth(m, 2024) // leap year upper bound
			for _, d := range dom.values {
				if d <= dim {
					ok = true
					break
				}
			}
			if ok {
				break
			}
		}
		if !ok {
			w = append(w, "day-of-month never occurs in the selected month(s) — expression never fires")
		}
	}
	// seconds field high frequency
	if ce.HasSec {
		sec := ce.field(fkSecond)
		if sec.any || len(sec.values) > 30 {
			w = append(w, "seconds field is dense — can fire many times per minute")
		}
	}
	// overnight / business-hours hints
	if !hour.any {
		night := 0
		for _, h := range hour.values {
			if h >= 0 && h <= 5 {
				night++
			}
		}
		if night == len(hour.values) && len(hour.values) > 0 {
			w = append(w, "only fires overnight (00:00-05:59)")
		}
	}
	return w
}

func daysInMonth(month, year int) int {
	return time.Date(year, time.Month(month)+1, 0, 0, 0, 0, 0, time.UTC).Day()
}

// FrequencyEstimate returns approximate runs per day.
func (ce *CronExpr) FrequencyEstimate() float64 {
	if ce.Macro == "@reboot" {
		return 0
	}
	minN := float64(len(ce.field(fkMinute).values))
	hourN := float64(len(ce.field(fkHour).values))
	dom := ce.field(fkDom)
	dow := ce.field(fkDow)
	monthN := float64(len(ce.field(fkMonth).values)) / 12.0
	dayFactor := 1.0
	if !dom.any && !dow.any {
		// OR: rough union
		dayFactor = float64(len(dom.values))/30.0 + float64(len(dow.values))/7.0
		if dayFactor > 1 {
			dayFactor = 1
		}
	} else if !dom.any {
		dayFactor = float64(len(dom.values)) / 30.0
	} else if !dow.any {
		dayFactor = float64(len(dow.values)) / 7.0
	}
	perDay := minN * hourN * dayFactor * monthN
	if ce.HasSec {
		perDay *= float64(len(ce.field(fkSecond).values))
	}
	return perDay
}
