package main

import (
	"fmt"
)

// ---------------------------------------------------------------------------
// Field reference
// ---------------------------------------------------------------------------

func tuiFieldRef() {
	clear()
	banner()
	fmt.Println("  " + col("Cron field reference", CY+B))
	rows := [][]string{
		{"1 (or 0 if 6-field)", "second", "0-59", "6-field only"},
		{"1 (2 if 6f)", "minute", "0-59", ""},
		{"2 (3)", "hour", "0-23", ""},
		{"3 (4)", "day-of-month", "1-31", "L W (Quartz)"},
		{"4 (5)", "month", "1-12 / JAN-DEC", ""},
		{"5 (6)", "day-of-week", "0-7 / SUN-SAT", "0 and 7 = Sunday; L # (Quartz)"},
	}
	table([]string{"POS", "FIELD", "RANGE", "SPECIALS"}, rows)
	fmt.Println()
	info("Operators: * (any)  , (list)  - (range)  / (step)  ? (Quartz any)")
	info("Macros: @yearly @monthly @weekly @daily @hourly @reboot")
	info("DOM+DOW both set → OR semantics (classic Vixie/cron)")
	pause()
}
