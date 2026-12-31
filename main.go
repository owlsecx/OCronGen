// OCronGen — Cron Builder/Validator/Explainer
// Part of the OWL security suite.  Author: khaled.s.haddad   Site: owlsec.org
// Language: Go (stdlib only, CGO disabled, static single-file build).
//
// OCronGen is a professional, offline-first Cron Builder/Validator/Explainer with an interactive cyan
// TUI and a full CLI (flag-based) supporting txt|md|json|csv|sarif exports, MITRE
// ATT&CK tagging on findings where meaningful, and A+..F posture grading.

package main

import (
	"flag"
	"fmt"
	"os"
	"sort"
	"strings"
	"time"
)

const (
	APPNAME = "OCronGen"
	SUITE   = "Owl Cron Suite"
	TAGLINE = "Cron Builder/Validator/Explainer"
	SUBLINE = "Build · Validate · Explain · Next-Runs · Audit · Convert · Grade"
	VERSION = "2.0.0"
)

// ---------------------------------------------------------------------------
// CLI
// ---------------------------------------------------------------------------

func usage() {
	banner()
	fmt.Println(col("  USAGE", CY+B) + "  " + APPNAME + " [flags]")
	fmt.Println(col("  No flags → interactive TUI.  Flags → one-shot CLI.", GY))
	fmt.Println()
	printHelpSection("EXPRESSION", []string{
		"--expr EXPR        cron expression (5- or 6-field) or @macro",
		"--quartz           enable Quartz/Spring specials (L, W, #, ?)",
		"--build M H DOM MON DOW   build an expression from field tokens",
	})
	printHelpSection("SCHEDULE", []string{
		"--next N           show next N run times (default 10)",
		"--prev N           show previous N run times",
		"--tz ZONE          IANA timezone (default local)",
		"--from RFC3339     start time for next/prev (default now)",
	})
	printHelpSection("CRONTAB FILE", []string{
		"--crontab FILE     parse+audit a full crontab file",
		"--system           the file has a user field (found by itself for /etc/crontab, cron.d)",
	})
	printHelpSection("REFERENCE", []string{
		"--templates        list common schedule templates",
		"--template NAME    use a named template as --expr",
		"--macros           list @macro expansions",
		"--heatmap          ASCII calendar of runs this month",
		"--gaps             inter-run duration stats",
		"--systemd          convert to systemd OnCalendar= (simple exprs)",
		"--diff EXPR        field-by-field compare with another expression",
	})
	printHelpSection("ANALYSIS", []string{
		"--at RFC3339       test whether the schedule fires at a time (exit 0/1)",
		"--count-range A,B  count runs between two dates (YYYY-MM-DD or RFC3339)",
		"--lint             style/safety suggestions + normalized form",
		"--normalize        print the canonical (collapsed) expression",
		"--dst              daylight-saving transition risks (pair with --tz)",
	})
	printHelpSection("CONVERT", []string{
		"--convert TARGET   systemd | quartz | k8s | actions | jenkins | aws",
	})
	printHelpSection("REPORTING", []string{
		"--format FMT       txt|md|json|csv|sarif|html (default: by the ending of --output)",
		"--output FILE      write report to FILE",
		"--no-color",
	})
	printHelpSection("GENERAL", []string{"--demo  --selftest  --version  -h/--help"})
	printHelpSection("EXAMPLES", []string{
		APPNAME + " --expr '*/5 9-17 * * 1-5' --next 5 --tz America/New_York",
		APPNAME + " --template nightly-backup --format json",
		APPNAME + " --crontab /etc/crontab --format sarif --output cron.sarif",
	})
	line(64)
}

func printVersion() {
	fmt.Printf("%s %s  (OWL suite — khaled.s.haddad / owlsec.org)\n", APPNAME, VERSION)
}

var lastReport *Report
var lastExpr *CronExpr

func main() {
	var (
		expr, tz, from, format, output, crontab, template, buildMin, buildHour, buildDom, buildMon, buildDow string
		nextN, prevN                                                                                         int
		quartz, nocolor, demo, selftest, showVer, showTpl, showMacros                                        bool
	)
	fs := flag.NewFlagSet(APPNAME, flag.ContinueOnError)
	fs.SetOutput(os.Stdout)
	fs.Usage = usage
	fs.StringVar(&expr, "expr", "", "")
	fs.StringVar(&expr, "e", "", "")
	fs.BoolVar(&quartz, "quartz", false, "")
	fs.IntVar(&nextN, "next", 10, "")
	fs.IntVar(&prevN, "prev", 0, "")
	fs.StringVar(&tz, "tz", "", "")
	fs.StringVar(&from, "from", "", "")
	fs.StringVar(&crontab, "crontab", "", "")
	fs.StringVar(&template, "template", "", "")
	fs.BoolVar(&showTpl, "templates", false, "")
	fs.BoolVar(&showMacros, "macros", false, "")
	fs.StringVar(&buildMin, "build-min", "", "")
	fs.StringVar(&buildHour, "build-hour", "", "")
	fs.StringVar(&buildDom, "build-dom", "", "")
	fs.StringVar(&buildMon, "build-mon", "", "")
	fs.StringVar(&buildDow, "build-dow", "", "")
	fs.StringVar(&format, "format", "", "")
	fs.StringVar(&output, "output", "", "")
	fs.BoolVar(&nocolor, "no-color", false, "")
	fs.BoolVar(&demo, "demo", false, "")
	fs.BoolVar(&selftest, "selftest", false, "")
	fs.BoolVar(&showVer, "version", false, "")
	heatmapF := fs.Bool("heatmap", false, "")
	gapsF := fs.Bool("gaps", false, "")
	systemdF := fs.Bool("systemd", false, "")
	diffF := fs.String("diff", "", "")
	corpusF := fs.Bool("corpus", false, "")
	convertF := fs.String("convert", "", "")
	atF := fs.String("at", "", "")
	countRangeF := fs.String("count-range", "", "")
	lintF := fs.Bool("lint", false, "")
	normalizeF := fs.Bool("normalize", false, "")
	dstF := fs.Bool("dst", false, "")
	systemCronF := fs.Bool("system", false, "")
	// --build takes the five field tokens that follow it (M H DOM MON DOW).
	args := os.Args[1:]
	var buildToks []string
	for i, a := range args {
		if a == "--build" || a == "-build" {
			if i+5 >= len(args) {
				errMsg("--build needs 5 field tokens: M H DOM MON DOW")
				os.Exit(2)
			}
			buildToks = append(buildToks, args[i+1:i+6]...)
			args = append(append([]string{}, args[:i]...), args[i+6:]...)
			break
		}
	}
	if err := fs.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return
		}
		errMsg(err.Error())
		os.Exit(2)
	}
	if nocolor {
		noColor = true
	}
	if f, err := chooseFormat(format, output); err != nil {
		errMsg(err.Error())
		os.Exit(2)
	} else {
		format = f
	}
	loc := time.Local
	if tz != "" {
		l, err := time.LoadLocation(tz)
		if err != nil {
			errMsg("bad timezone: " + err.Error())
			os.Exit(2)
		}
		loc = l
	}
	start := time.Now()
	if from != "" {
		t, err := time.Parse(time.RFC3339, from)
		if err != nil {
			errMsg("--from must be RFC3339")
			os.Exit(2)
		}
		start = t
	}
	switch {
	case showVer:
		printVersion()
		return
	case selftest:
		runSelfTest()
		return
	case demo:
		runDemo(format, output)
		return
	case corpusF != nil && *corpusF:
		p, f, fails := runCorpus(quartz)
		fmt.Printf("corpus: %d passed, %d failed\n", p, f)
		for _, x := range fails {
			fmt.Println(" FAIL", x)
		}
		if f > 0 {
			os.Exit(1)
		}
		return
	case showTpl:
		banner()
		printTemplates()
		return
	case showMacros:
		banner()
		rows := [][]string{}
		for k, v := range macros {
			rows = append(rows, []string{k, v})
		}
		sort.Slice(rows, func(i, j int) bool { return rows[i][0] < rows[j][0] })
		table([]string{"MACRO", "EXPANDS TO"}, rows)
		return
	case crontab != "":
		data, err := os.ReadFile(crontab)
		if err != nil {
			errMsg(err.Error())
			os.Exit(1)
		}
		ents := parseCrontab(string(data), quartz)
		if *systemCronF || systemCrontab(crontab, string(data)) {
			ents = dropUser(ents)
		}
		if !hasJobs(ents) {
			errMsg("not graded: " + crontab + " holds no cron job")
			os.Exit(1)
		}
		rep := crontabReport(ents, loc)
		rep.Target = crontab
		if err := emit(rep, format, output); err != nil {
			errMsg(err.Error())
			os.Exit(1)
		}
		return
	}
	if template != "" {
		t, ok := templateByName(template)
		if !ok {
			errMsg("unknown template: " + template)
			os.Exit(2)
		}
		expr = t.expr
	}
	if buildToks != nil {
		expr = buildCron(orStar(buildToks[0]), orStar(buildToks[1]), orStar(buildToks[2]), orStar(buildToks[3]), orStar(buildToks[4]))
	} else if buildMin != "" {
		expr = buildCron(orStar(buildMin), orStar(buildHour), orStar(buildDom), orStar(buildMon), orStar(buildDow))
	}
	if expr == "" {
		interactive()
		return
	}
	ce, err := ParseCron(expr, quartz)
	if err != nil {
		errMsg(err.Error())
		os.Exit(1)
	}
	lastExpr = ce
	if prevN > 0 {
		for i, t := range ce.PrevN(start, prevN, loc) {
			fmt.Printf("prev_%d = %s\n", i+1, t.Format("2006-01-02 15:04:05 MST"))
		}
	}
	if *heatmapF {
		now := time.Now().In(loc)
		banner()
		fmt.Print(calendarHeatmap(ce, now.Year(), now.Month(), loc))
		return
	}
	if *gapsF {
		banner()
		kvTable(interRunStats(ce, 50, loc))
		return
	}
	if *systemdF {
		cal, note := toSystemdOnCalendar(ce)
		if cal != "" {
			fmt.Println("OnCalendar=" + cal)
		}
		fmt.Println(note)
		return
	}
	if *diffF != "" {
		other, err := ParseCron(*diffF, quartz)
		if err != nil {
			errMsg(err.Error())
			os.Exit(1)
		}
		banner()
		kvTable(diffExprs(ce, other))
		return
	}
	if *convertF != "" {
		banner()
		body, notes := convertTo(ce, *convertF)
		if body != "" {
			fmt.Println(body)
			fmt.Println()
		}
		for _, n := range notes {
			info(n)
		}
		return
	}
	if *atF != "" {
		t, err := parseFlexTime(*atF)
		if err != nil {
			errMsg(err.Error())
			os.Exit(2)
		}
		if ce.Matches(t) {
			okMsg("fires at " + t.Format(time.RFC3339))
			return
		}
		warnMsg("does not fire at " + t.Format(time.RFC3339))
		os.Exit(1)
	}
	if *countRangeF != "" {
		parts := strings.SplitN(*countRangeF, ",", 2)
		if len(parts) != 2 {
			errMsg("--count-range expects A,B (e.g. 2026-01-01,2026-12-31)")
			os.Exit(2)
		}
		ta, e1 := parseFlexTime(parts[0])
		tb, e2 := parseFlexTime(parts[1])
		if e1 != nil || e2 != nil {
			errMsg("--count-range: bad date (use YYYY-MM-DD or RFC3339)")
			os.Exit(2)
		}
		n, capped := countRuns(ce, ta, tb, loc)
		fmt.Println(n)
		if capped {
			warnMsg("search window capped — value is a lower bound")
		}
		return
	}
	if *lintF {
		banner()
		for _, l := range lintExpr(ce) {
			info(l)
		}
		okMsg("normalized: " + normalizeExpr(ce))
		return
	}
	if *normalizeF {
		fmt.Println(normalizeExpr(ce))
		return
	}
	if *dstF {
		banner()
		for _, l := range dstWarnings(ce, loc, start) {
			info(l)
		}
		return
	}
	rep := buildReport(ce, loc, nextN, start)
	lastReport = rep
	if err := emit(rep, format, output); err != nil {
		errMsg(err.Error())
		os.Exit(1)
	}
}

func orStar(s string) string {
	if s == "" {
		return "*"
	}
	return s
}
