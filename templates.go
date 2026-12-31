package main

import (
	"strings"
)

// ---------------------------------------------------------------------------
// Builder helpers + templates
// ---------------------------------------------------------------------------

func buildCron(min, hour, dom, month, dow string) string {
	return strings.Join([]string{min, hour, dom, month, dow}, " ")
}

type cronTemplate struct {
	name string
	expr string
	desc string
}

var templates = []cronTemplate{
	{"every-minute", "* * * * *", "Every minute"},
	{"every-5-min", "*/5 * * * *", "Every 5 minutes"},
	{"every-15-min", "*/15 * * * *", "Every 15 minutes"},
	{"every-30-min", "*/30 * * * *", "Every 30 minutes"},
	{"hourly", "0 * * * *", "At minute 0 of every hour"},
	{"every-2-hours", "0 */2 * * *", "Every 2 hours"},
	{"daily-midnight", "0 0 * * *", "Daily at 00:00"},
	{"daily-noon", "0 12 * * *", "Daily at 12:00"},
	{"weekdays-9am", "0 9 * * 1-5", "Weekdays at 09:00"},
	{"weekends-10am", "0 10 * * 0,6", "Weekends at 10:00"},
	{"monday-morning", "0 8 * * 1", "Mondays at 08:00"},
	{"friday-afternoon", "30 16 * * 5", "Fridays at 16:30"},
	{"monthly-1st", "0 0 1 * *", "1st of each month at midnight"},
	{"monthly-last-fri", "0 18 * * 5L", "Last Friday of month at 18:00 (Quartz)"},
	{"quarterly", "0 0 1 1,4,7,10 *", "Quarterly on the 1st"},
	{"yearly", "0 0 1 1 *", "Yearly on Jan 1"},
	{"business-hours-hourly", "0 9-17 * * 1-5", "Hourly 09-17 on weekdays"},
	{"nightly-backup", "30 2 * * *", "Nightly backup at 02:30"},
	{"logrotate-ish", "0 0 * * 0", "Weekly Sunday midnight"},
	{"every-10-sec", "*/10 * * * * *", "Every 10 seconds (6-field)"},
}

func printTemplates() {
	rows := [][]string{}
	for _, t := range allTemplates() {
		rows = append(rows, []string{t.name, t.expr, t.desc})
	}
	table([]string{"NAME", "EXPR", "DESCRIPTION"}, rows)
}

func templateByName(name string) (cronTemplate, bool) {
	for _, t := range allTemplates() {
		if t.name == name {
			return t, true
		}
	}
	return cronTemplate{}, false
}
