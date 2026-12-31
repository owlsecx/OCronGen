package main

import (
	"fmt"
	"time"
)

// ---------------------------------------------------------------------------
// Part 6 — extended template library, holiday-skip advice, validation corpus.
// ---------------------------------------------------------------------------

var moreTemplates = []cronTemplate{
	{"every-10-min", "*/10 * * * *", "Every 10 minutes"},
	{"every-20-min", "*/20 * * * *", "Every 20 minutes"},
	{"bi-hourly", "0 */2 * * *", "Every other hour"},
	{"six-hourly", "0 */6 * * *", "Every 6 hours"},
	{"twice-daily", "0 0,12 * * *", "Midnight and noon"},
	{"weekday-lunch", "0 12 * * 1-5", "Weekday noon"},
	{"weekday-eod", "0 18 * * 1-5", "Weekday 18:00"},
	{"sat-morning", "0 9 * * 6", "Saturday 09:00"},
	{"sun-evening", "0 20 * * 0", "Sunday 20:00"},
	{"1st-and-15th", "0 6 1,15 * *", "1st and 15th at 06:00"},
	{"workday-open", "0 8 * * 1-5", "Weekday open 08:00"},
	{"workday-close", "30 17 * * 1-5", "Weekday close 17:30"},
	{"jan-1", "0 0 1 1 *", "New Year midnight"},
	{"tax-day-ish", "0 9 15 4 *", "Apr 15 09:00"},
	{"monthly-report", "0 7 1 * *", "Monthly report 07:00 on the 1st"},
	{"weekly-digest", "0 8 * * 1", "Monday digest 08:00"},
	{"offpeak-heavy", "0 3 * * *", "Off-peak heavy job 03:00"},
	{"top-of-hour", "0 * * * *", "Top of every hour"},
	{"bottom-of-hour", "30 * * * *", "Bottom of every hour"},
	{"quarter-hours", "0,15,30,45 * * * *", "Every quarter hour"},
}

func allTemplates() []cronTemplate {
	return append(append([]cronTemplate{}, templates...), moreTemplates...)
}

func holidaySkipAdvice(ce *CronExpr) []string {
	var out []string
	dow := ce.field(fkDow)
	dom := ce.field(fkDom)
	if dow.any && dom.any {
		out = append(out, "Runs every day including holidays — consider wrapping the command with a holiday calendar check.")
	}
	if !dow.any {
		weekendOnly := true
		for _, d := range dow.values {
			if d != 0 && d != 6 {
				weekendOnly = false
				break
			}
		}
		if weekendOnly {
			out = append(out, "Weekend-only schedule — holiday overlap is usually fine.")
		}
	}
	if len(out) == 0 {
		out = append(out, "No specific holiday guidance; verify manually against your org calendar.")
	}
	return out
}

type corpusCase struct {
	expr  string
	valid bool
	note  string
}

var validationCorpus = []corpusCase{
	{"* * * * *", true, "every minute"},
	{"0 0 * * *", true, "daily midnight"},
	{"*/5 * * * *", true, "step 5"},
	{"0 9-17 * * 1-5", true, "business hours"},
	{"@hourly", true, "macro"},
	{"@reboot", true, "reboot macro"},
	{"0 0 31 2 *", true, "valid syntax, impossible date"},
	{"60 * * * *", false, "minute out of range"},
	{"0 24 * * *", false, "hour out of range"},
	{"0 0 32 * *", false, "DOM out of range"},
	{"0 0 * 13 *", false, "month out of range"},
	{"0 0 * * 8", false, "DOW out of range"},
	{"0 0 * * SUN", true, "named DOW"},
	{"0 0 1 JAN *", true, "named month"},
	{"0 0 * * 7", true, "DOW 7 = Sunday"},
	{"* * *", false, "too few fields"},
	{"* * * * * * *", false, "too many fields"},
	{"0 0 1W * *", false, "W requires --quartz"},
	{"*/10 * * * * *", true, "6-field every 10s"},
	{"0 0 L * *", false, "L requires --quartz"},
}

func runCorpus(quartz bool) (pass, fail int, failures []string) {
	for _, c := range validationCorpus {
		_, err := ParseCron(c.expr, quartz)
		ok := err == nil
		if ok == c.valid {
			pass++
		} else {
			fail++
			failures = append(failures, fmt.Sprintf("%q want valid=%v got err=%v (%s)", c.expr, c.valid, err, c.note))
		}
	}
	return
}

func tuiCorpus() {
	clear()
	banner()
	p, f, fails := runCorpus(false)
	okMsg(fmt.Sprintf("corpus: %d passed, %d failed", p, f))
	for _, x := range fails {
		errMsg(x)
	}
	pause()
}

func tuiHoliday() {
	clear()
	banner()
	if lastExpr == nil {
		warnMsg("parse an expression first")
		pause()
		return
	}
	for _, a := range holidaySkipAdvice(lastExpr) {
		info(a)
	}
	pause()
}

// describeFrequency returns a human label for a runs-per-day estimate.
func describeFrequency(perDay float64) string {
	switch {
	case perDay <= 0:
		return "never / on-boot only"
	case perDay < 1:
		return "less than daily"
	case perDay < 2:
		return "about once daily"
	case perDay < 24:
		return "several times per day"
	case perDay < 288:
		return "many times per hour"
	case perDay < 1440:
		return "near-continuous (every few minutes)"
	default:
		return "extreme (multiple times per minute)"
	}
}

// nextRunOrNever returns the next run formatted, or a sentinel.
func nextRunOrNever(ce *CronExpr, loc *time.Location, from time.Time) string {
	runs := ce.NextN(from, 1, loc)
	if len(runs) == 0 {
		return "(none in search window)"
	}
	return runs[0].Format("2006-01-02 15:04:05 MST")
}

// isBusinessHoursOnly reports whether every hour value is in 09-17.
func isBusinessHoursOnly(ce *CronExpr) bool {
	h := ce.field(fkHour)
	if h == nil || h.any {
		return false
	}
	for _, v := range h.values {
		if v < 9 || v > 17 {
			return false
		}
	}
	return true
}

// runsPerWeek estimates weekly firings from the per-day figure.
func runsPerWeek(ce *CronExpr) float64 { return ce.FrequencyEstimate() * 7 }

// runsPerYear estimates yearly firings.
func runsPerYear(ce *CronExpr) float64 { return ce.FrequencyEstimate() * 365.25 }

// fieldCardinality returns how many discrete values a field expands to.
func fieldCardinality(ce *CronExpr, k fieldKind) int {
	f := ce.field(k)
	if f == nil {
		return 0
	}
	return len(f.values)
}

func warningCount(ce *CronExpr) int { return len(ce.Warnings) }
