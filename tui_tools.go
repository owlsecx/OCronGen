package main

import (
	"fmt"
	"strings"
	"time"
)

// ---- new interactive screens -------------------------------------------

func tuiConvert() {
	clear()
	banner()
	header("Convert Schedule")
	if lastExpr == nil {
		warnMsg("parse an expression first (menu option 1)")
		pause()
		return
	}
	t := prompt("target (systemd/quartz/k8s/actions/jenkins/aws)")
	body, notes := convertTo(lastExpr, t)
	if body != "" {
		fmt.Println()
		fmt.Println(col(body, W))
	}
	fmt.Println()
	for _, n := range notes {
		info(n)
	}
	pause()
}

func tuiCountRange() {
	clear()
	banner()
	header("Count Runs In Range")
	if lastExpr == nil {
		warnMsg("parse an expression first (menu option 1)")
		pause()
		return
	}
	ta, e1 := parseFlexTime(prompt("from (YYYY-MM-DD or RFC3339)"))
	tb, e2 := parseFlexTime(prompt("to   (YYYY-MM-DD or RFC3339)"))
	if e1 != nil || e2 != nil {
		errMsg("bad date — use 2026-01-31 or a full RFC3339 timestamp")
		pause()
		return
	}
	n, capped := countRuns(lastExpr, ta, tb, time.Local)
	okMsg(fmt.Sprintf("%s run(s) between %s and %s", commaInt(int64(n)),
		ta.Format("2006-01-02"), tb.Format("2006-01-02")))
	if capped {
		warnMsg("search window was capped — result is a lower bound")
	}
	pause()
}

func tuiAt() {
	clear()
	banner()
	header("Point-in-time Check")
	if lastExpr == nil {
		warnMsg("parse an expression first (menu option 1)")
		pause()
		return
	}
	t, err := parseFlexTime(prompt("datetime (YYYY-MM-DD HH:MM or RFC3339)"))
	if err != nil {
		errMsg(err.Error())
		pause()
		return
	}
	if lastExpr.Matches(t) {
		okMsg("YES — the schedule fires at " + t.Format("2006-01-02 15:04:05 MST"))
	} else {
		warnMsg("NO — the schedule does not fire at " + t.Format("2006-01-02 15:04:05 MST"))
	}
	pause()
}

func tuiLint() {
	clear()
	banner()
	header("Lint & Normalize")
	if lastExpr == nil {
		warnMsg("parse an expression first (menu option 1)")
		pause()
		return
	}
	for _, l := range lintExpr(lastExpr) {
		info(l)
	}
	fmt.Println()
	okMsg("normalized: " + normalizeExpr(lastExpr))
	pause()
}

func tuiDST() {
	clear()
	banner()
	header("DST Transition Check")
	if lastExpr == nil {
		warnMsg("parse an expression first (menu option 1)")
		pause()
		return
	}
	loc := time.Local
	if tz := prompt("timezone (blank=local)"); tz != "" {
		if l, err := time.LoadLocation(tz); err == nil {
			loc = l
		} else {
			errMsg(err.Error())
			pause()
			return
		}
	}
	for _, l := range dstWarnings(lastExpr, loc, time.Now()) {
		if strings.HasPrefix(strings.TrimSpace(l), "→") {
			info(l)
		} else {
			warnMsg(l)
		}
	}
	pause()
}
