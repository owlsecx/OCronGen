package main

import (
	"fmt"
	"os"
	"sort"
	"time"
)

// ---------------------------------------------------------------------------
// Interactive TUI
// ---------------------------------------------------------------------------

func interactive() {
	items := []menuItem{
		{"1", "Parse & Explain", "Parse, explain & grade an expression", GRN},
		{"2", "Next Runs", "Upcoming N run times (timezone-aware)", CY},
		{"3", "Previous Runs", "Past N run times", YLW},
		{"4", "Build Expression", "Compose from individual fields", MG},
		{"5", "Templates", "Browse common schedule presets", OR},
		{"6", "Macros", "@daily / @hourly … expansions", BL},
		{"7", "Audit Crontab", "Parse & security-audit a crontab file", R},
		{"8", "Overlap Check", "Find simultaneous firings", W},
		{"9", "Random Expr", "Generate valid random schedules", CY},
		{"10", "Field Reference", "Fields, ranges & operators", MG},
		{"11", "Gap Stats", "Inter-run duration analysis", GRN},
		{"12", "Calendar Heatmap", "Month view of run density", OR},
		{"13", "Convert", "systemd / k8s / Actions / Quartz / AWS", CY},
		{"14", "Diff", "Compare two expressions", YLW},
		{"15", "Holiday Advice", "Holiday-overlap guidance", BL},
		{"16", "Count In Range", "Count runs between two dates", MG},
		{"17", "Fires At?", "Test if it runs at a given time", GRN},
		{"18", "Lint / Normalize", "Suggestions & canonical form", OR},
		{"19", "DST Check", "Daylight-saving transition risks", R},
		{"20", "Validation Corpus", "Run internal test corpus", CY},
		{"21", "Export Report", "Save last report to a file", YLW},
		{"22", "Self-Test", "Run built-in self-tests", GRN},
	}
	for {
		switch showMenu("Cron Builder / Validator / Explainer", items) {
		case "1":
			tuiParse()
		case "2":
			tuiNext()
		case "3":
			tuiPrev()
		case "4":
			tuiBuild()
		case "5":
			clear()
			banner()
			printTemplates()
			pause()
		case "6":
			tuiMacros()
		case "7":
			tuiCrontab()
		case "8":
			tuiOverlap()
		case "9":
			tuiRandom()
		case "10":
			tuiFieldRef()
		case "11":
			tuiGaps()
		case "12":
			tuiHeatmap()
		case "13":
			tuiConvert()
		case "14":
			tuiDiff()
		case "15":
			tuiHoliday()
		case "16":
			tuiCountRange()
		case "17":
			tuiAt()
		case "18":
			tuiLint()
		case "19":
			tuiDST()
		case "20":
			tuiCorpus()
		case "21":
			tuiExport()
		case "22":
			clear()
			banner()
			runSelfTest()
			pause()
		case "h", "H", "help", "?":
			tuiHelp()
		case "0", "00", "q", "Q", "exit", "":
			clear()
			okMsg("goodbye — owlsec.org")
			return
		default:
			warnMsg("unknown selection")
			pause()
		}
	}
}

func tuiParse() {
	clear()
	banner()
	s := prompt("cron expression or @macro")
	q := prompt("quartz specials? y/N") == "y"
	ce, err := ParseCron(s, q)
	if err != nil {
		errMsg(err.Error())
		pause()
		return
	}
	lastExpr = ce
	okMsg(ce.Explain())
	for _, w := range ce.Warnings {
		warnMsg(w)
	}
	lastReport = buildReport(ce, time.Local, 5, time.Now())
	fmt.Println()
	showFindingsTUI(lastReport)
	pause()
}

func tuiNext() {
	clear()
	banner()
	if lastExpr == nil {
		warnMsg("parse an expression first")
		pause()
		return
	}
	n := atoiSafe(prompt("how many (blank=10)"), 10)
	tz := prompt("timezone (blank=local)")
	loc := time.Local
	if tz != "" {
		if l, err := time.LoadLocation(tz); err == nil {
			loc = l
		} else {
			errMsg(err.Error())
			pause()
			return
		}
	}
	for i, t := range lastExpr.NextN(time.Now(), n, loc) {
		okMsg(fmt.Sprintf("#%d  %s", i+1, t.Format("2006-01-02 15:04:05 MST")))
	}
	pause()
}

func tuiPrev() {
	clear()
	banner()
	if lastExpr == nil {
		warnMsg("parse an expression first")
		pause()
		return
	}
	n := atoiSafe(prompt("how many (blank=5)"), 5)
	for i, t := range lastExpr.PrevN(time.Now(), n, time.Local) {
		okMsg(fmt.Sprintf("#%d  %s", i+1, t.Format("2006-01-02 15:04:05 MST")))
	}
	pause()
}

func tuiBuild() {
	clear()
	banner()
	info("enter field tokens (* , -/ ranges, names OK)")
	min := orStar(prompt("minute"))
	hour := orStar(prompt("hour"))
	dom := orStar(prompt("day-of-month"))
	mon := orStar(prompt("month"))
	dow := orStar(prompt("day-of-week"))
	expr := buildCron(min, hour, dom, mon, dow)
	okMsg("built: " + expr)
	ce, err := ParseCron(expr, false)
	if err != nil {
		errMsg(err.Error())
	} else {
		lastExpr = ce
		info(ce.Explain())
		lastReport = buildReport(ce, time.Local, 5, time.Now())
	}
	pause()
}

func tuiMacros() {
	clear()
	banner()
	rows := [][]string{}
	for k, v := range macros {
		rows = append(rows, []string{k, v})
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i][0] < rows[j][0] })
	table([]string{"MACRO", "EXPANDS TO"}, rows)
	pause()
}

func tuiCrontab() {
	clear()
	banner()
	path := prompt("crontab file path")
	data, err := os.ReadFile(path)
	if err != nil {
		errMsg(err.Error())
		pause()
		return
	}
	ents := parseCrontab(string(data), false)
	if systemCrontab(path, string(data)) {
		ents = dropUser(ents)
	}
	if !hasJobs(ents) {
		errMsg("Not graded: there is no cron job in it.")
		pause()
		return
	}
	lastReport = crontabReport(ents, time.Local)
	for _, kv := range lastReport.Stats {
		info(kv.K + " = " + kv.V)
	}
	fmt.Println()
	showFindingsTUI(lastReport)
	pause()
}

func tuiExport() {
	clear()
	banner()
	if lastReport == nil {
		warnMsg("nothing to export")
		pause()
		return
	}
	f := prompt("format txt/md/json/csv/sarif/html (blank = by the file name)")
	o := prompt("output file (blank=stdout)")
	if k, err := chooseFormat(f, o); err == nil {
		f = k
	}
	if err := emit(lastReport, f, o); err != nil {
		errMsg(err.Error())
	}
	pause()
}
