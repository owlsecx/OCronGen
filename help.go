package main

import (
	"fmt"
	"strings"
)

// ---------------------------------------------------------------------------
// Help & Usage  (interactive menu [H])
// Page 1: in-app guide (what the tool does, every menu option, tips).
// Page 2: the full command-line reference (same text as --help).
// ---------------------------------------------------------------------------

type owlHelpItem struct{ key, text string }

func owlHelpWrap(s string, width int) []string {
	var out []string
	for _, para := range strings.Split(s, "\n") {
		words := strings.Fields(para)
		if len(words) == 0 {
			out = append(out, "")
			continue
		}
		cur := ""
		for _, w := range words {
			if cur != "" && len([]rune(cur))+1+len([]rune(w)) > width {
				out = append(out, cur)
				cur = w
			} else if cur == "" {
				cur = w
			} else {
				cur += " " + w
			}
		}
		out = append(out, cur)
	}
	return out
}

func owlHelpTitle(t string) {
	fmt.Println()
	fmt.Println("  " + col("▸ "+t, B+CY))
}

func owlHelpPara(lines []string) {
	for _, l := range lines {
		for _, w := range owlHelpWrap(l, 60) {
			fmt.Println("    " + col(w, W))
		}
	}
}

func owlHelpRows(items []owlHelpItem) {
	kw := 0
	for _, it := range items {
		if n := len([]rune(it.key)); n > kw {
			kw = n
		}
	}
	for _, it := range items {
		k := "[" + it.key + "]" + strings.Repeat(" ", kw-len([]rune(it.key)))
		for i, w := range owlHelpWrap(it.text, 56-kw) {
			if i == 0 {
				fmt.Println("    " + col(k, YLW+B) + "  " + col(w, W))
			} else {
				fmt.Println("    " + strings.Repeat(" ", kw+2) + "  " + col(w, W))
			}
		}
	}
}

func owlHelpRule() { fmt.Println(col(strings.Repeat("─", 66), CY)) }

func tuiHelp() {
	clear()
	banner()
	owlHelpRule()
	fmt.Println("  " + col("⬡  Help & Usage — "+APPNAME, B+CY))
	owlHelpRule()
	owlHelpTitle("WHAT IT DOES")
	owlHelpPara(owlHelpAbout)
	owlHelpTitle("HOW TO USE THE MENU")
	owlHelpPara(owlHelpFlow)
	owlHelpTitle("MENU OPTIONS")
	owlHelpRows(owlHelpMenu)
	owlHelpTitle("TIPS")
	owlHelpRows(owlHelpTips)
	fmt.Println()
	owlHelpRule()
	fmt.Println("  " + col("Next page: command-line flags & copy-paste examples", DIM))
	pause()
	clear()
	owlHelpCLI()
	fmt.Println()
	fmt.Println("  " + col("Tip: the same reference is printed by  "+APPNAME+" --help", DIM))
	pause()
}

var owlHelpAbout = []string{
	"OCronGen builds, validates and explains cron schedules. It shows the next and previous run times in any timezone, audits whole crontab files for risky commands, converts schedules to systemd / Kubernetes / GitHub Actions / Quartz / Jenkins / AWS, and grades each expression.",
	"Standard 5-field cron (minute hour day-of-month month day-of-week), 6-field Quartz with seconds, and @macros (@daily, @hourly, @reboot ...) are all supported.",
}

var owlHelpFlow = []string{
	"Type the number of an option and press Enter. Most options work on the expression you parsed last, so start with [1] Parse & Explain. Every screen ends with \"Press Enter to continue\" and returns here. [H] opens this help, [0] or q quits.",
	"Field syntax: * = any value, 1,15 = list, 9-17 = range, */5 = every 5th. Names such as MON-FRI and JAN are allowed. Quartz mode adds L (last), W (weekday), # (nth weekday) and ?.",
}

var owlHelpMenu = []owlHelpItem{
	{"1", "Parse & Explain: enter an expression (e.g. */5 9-17 * * 1-5 or @daily). Answer y to allow Quartz specials. Shows a plain-English explanation, warnings, a grade and security findings. The expression is remembered for the other options."},
	{"2", "Next Runs: how many runs (blank = 10) and a timezone such as Europe/Berlin (blank = local). Needs [1] first."},
	{"3", "Previous Runs: how many past runs (blank = 5). Needs [1] first."},
	{"4", "Build Expression: enter each field one by one (minute, hour, day-of-month, month, day-of-week); blank = *. The result is parsed and remembered."},
	{"5", "Templates: list of ready-made schedules (nightly backup, business hours, ...). Use a name later with --template NAME."},
	{"6", "Macros: what @yearly, @monthly, @weekly, @daily, @hourly and @reboot expand to."},
	{"7", "Audit Crontab: give a crontab file path (e.g. /etc/crontab). Every line is parsed and its command is checked for curl|sh, base64 execution, reverse shells, chmod 777, rm -rf, hard-coded secrets and more."},
	{"8", "Overlap Check: enter several expressions, one per line, then an empty line. Shows times when two or more of them fire together."},
	{"9", "Random Expr: how many (blank = 5) valid random expressions, useful for testing."},
	{"10", "Field Reference: cheat-sheet of fields, allowed ranges and operators."},
	{"11", "Gap Stats: shortest / longest / average time between runs of the last expression."},
	{"12", "Calendar Heatmap: this month as a calendar showing how many runs fall on each day."},
	{"13", "Convert: choose systemd, quartz, k8s, actions, jenkins or aws to get the same schedule in that format."},
	{"14", "Diff: enter expression A and B to compare them field by field."},
	{"15", "Holiday Advice: warns when the schedule fires on common public holidays."},
	{"16", "Count In Range: give a from and a to date (YYYY-MM-DD or RFC3339) and get the number of runs between them."},
	{"17", "Fires At?: give a date and time (YYYY-MM-DD HH:MM) and see whether the schedule runs at that minute."},
	{"18", "Lint / Normalize: style and safety suggestions plus the shortest canonical form of the expression."},
	{"19", "DST Check: give a timezone; shows runs that are skipped or repeated when the clocks change."},
	{"20", "Validation Corpus: runs the built-in set of known-good and known-bad expressions."},
	{"21", "Export Report: choose txt, md, json, csv or sarif and an output file (blank = print to screen) to save the last report."},
	{"22", "Self-Test: runs the internal self-tests to confirm the tool works correctly."},
}

var owlHelpTips = []owlHelpItem{
	{"*", "Cron uses the server's local time unless you pick a timezone, so check Next Runs with the timezone of the machine that will run the job."},
	{"*", "If both day-of-month and day-of-week are set (not *), cron runs when EITHER matches, not both."},
	{"*", "Use the command line for scripts and CI: --expr, --crontab and --format json/sarif (next page)."},
}

func owlHelpCLI() { usage() }
