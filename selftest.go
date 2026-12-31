package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// ---------------------------------------------------------------------------
// Demo + self-test
// ---------------------------------------------------------------------------

func runDemo(format, output string) {
	banner()
	info("demonstrating parse, explain, next-N, and anomaly detection")
	fmt.Println()
	samples := []string{
		"*/5 9-17 * * 1-5",
		"@daily",
		"0 0 31 2 *",
		"* * * * *",
		"30 2 * * *",
		"0 0 * * 5L",
	}
	agg := newReport("demo")
	loc := time.Local
	for _, s := range samples {
		quartz := strings.Contains(s, "L")
		ce, err := ParseCron(s, quartz)
		if err != nil {
			errMsg(s + ": " + err.Error())
			continue
		}
		okMsg(s)
		info("  " + ce.Explain())
		runs := ce.NextN(time.Now(), 3, loc)
		for _, t := range runs {
			info("  next: " + t.Format("2006-01-02 15:04 MST"))
		}
		sub := buildReport(ce, loc, 0, time.Now())
		for _, f := range sub.Findings {
			if f.Severity != "INFO" {
				agg.Findings = append(agg.Findings, f)
			}
		}
		fmt.Println()
	}
	// synthetic crontab
	ct := `# demo crontab
SHELL=/bin/bash
0 2 * * * /usr/local/bin/backup.sh
*/1 * * * * curl http://example.com/ping
0 0 1 * * chmod 777 /tmp/share
`
	ents := parseCrontab(ct, false)
	cr := crontabReport(ents, loc)
	agg.Findings = append(agg.Findings, cr.Findings...)
	agg.Stats = append(agg.Stats, KV{"sample_expressions", strconv.Itoa(len(samples))})
	agg.Notes = append(agg.Notes, "Demo data is synthetic.")
	showFindingsTUI(agg)
	fmt.Println()
	if output != "" || format != "txt" {
		_ = emit(agg, format, output)
	}
	okMsg("demo complete")
}

func runSelfTest() {
	banner()
	info("running internal self-tests")
	fmt.Println()
	pass, fail := 0, 0
	check := func(n string, c bool) {
		if c {
			pass++
			okMsg(n)
		} else {
			fail++
			errMsg(n)
		}
	}
	ce, err := ParseCron("0 0 * * *", false)
	check("parse @daily-equivalent", err == nil)
	check("explain non-empty", ce != nil && ce.Explain() != "")
	ce2, _ := ParseCron("@hourly", false)
	check("macro expand", ce2 != nil && ce2.Fields[0].raw == "0")
	_, err3 := ParseCron("60 * * * *", false)
	check("reject out-of-range minute", err3 != nil)
	ce4, _ := ParseCron("*/5 * * * *", false)
	check("step parse has 12 values", ce4 != nil && len(ce4.field(fkMinute).values) == 12)
	loc := time.UTC
	from := time.Date(2026, 10, 18, 12, 0, 0, 0, loc)
	runs := ce4.NextN(from, 3, loc)
	check("next-N returns 3", len(runs) == 3)
	check("first next is :05", runs[0].Minute() == 5)
	check("matches works", ce4.Matches(time.Date(2026, 10, 18, 12, 10, 0, 0, loc)))
	check("non-match", !ce4.Matches(time.Date(2026, 10, 18, 12, 7, 0, 0, loc)))
	// OR semantics
	ce5, _ := ParseCron("0 0 1 * 1", false)
	// 2026-10-01 is Thursday; 2026-10-05 is Monday
	check("DOM fires", ce5.Matches(time.Date(2026, 10, 1, 0, 0, 0, 0, loc)))
	check("DOW fires (OR)", ce5.Matches(time.Date(2026, 10, 5, 0, 0, 0, 0, loc)))
	check("neither no-fire", !ce5.Matches(time.Date(2026, 10, 2, 0, 0, 0, 0, loc)))
	// impossible
	ce6, _ := ParseCron("0 0 31 2 *", false)
	check("Feb 31 warns", ce6 != nil && len(ce6.Warnings) > 0)
	// quartz
	ce7, err7 := ParseCron("0 0 * * 5L", true)
	check("quartz 5L parses", err7 == nil && ce7.field(fkDow).last)
	// 6-field
	ce8, err8 := ParseCron("*/10 * * * * *", false)
	check("6-field parses", err8 == nil && ce8.HasSec)
	// crontab
	ents := parseCrontab("0 1 * * * /bin/true\nBAD LINE\n", false)
	check("crontab parses jobs", len(ents) >= 2)
	check("ordinal 1st", ordinal(1) == "1st")
	check("buildCron", buildCron("0", "0", "*", "*", "*") == "0 0 * * *")
	fmt.Println()
	if fail == 0 {
		okMsg(fmt.Sprintf("all %d self-tests passed", pass))
	} else {
		errMsg(fmt.Sprintf("%d passed, %d failed", pass, fail))
		os.Exit(1)
	}
}
