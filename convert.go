package main

import (
	"strings"
)

// ---- scheduler converters ----------------------------------------------

func convertTo(ce *CronExpr, target string) (string, []string) {
	switch strings.ToLower(strings.TrimSpace(target)) {
	case "systemd", "timer":
		cal, note := toSystemdOnCalendar(ce)
		if cal != "" {
			return "OnCalendar=" + cal, []string{note}
		}
		return "", []string{note}
	case "quartz":
		return toQuartz(ce)
	case "k8s", "kubernetes", "cronjob":
		return toK8sCronJob(ce)
	case "actions", "github", "gha":
		return toGitHubActions(ce)
	case "jenkins":
		return toJenkins(ce)
	case "aws", "eventbridge", "event-bridge":
		return toAWSEventBridge(ce)
	default:
		return "", []string{"unknown target '" + target + "' (systemd | quartz | k8s | actions | jenkins | aws)"}
	}
}

// quartzDow writes the days by name: cron counts SUN=0, Quartz and AWS SUN=1,
// but MON or MON-FRI mean the same everywhere.
func quartzDow(f *fieldSet) string {
	name := func(d int) string { return strings.ToUpper(dowName(d)[:3]) }
	return strings.Join(dayRuns(f, name, "-"), ",")
}

// dayRuns joins neighbouring days: 1,2,3,4,5 becomes one run MON-FRI.
func dayRuns(f *fieldSet, name func(int) string, dash string) []string {
	on := map[int]bool{}
	for _, v := range f.values {
		on[v%7] = true
	}
	var out []string
	for d := 0; d < 7; d++ {
		if !on[d] {
			continue
		}
		end := d
		for end < 6 && on[end+1] {
			end++
		}
		switch {
		case end-d >= 2:
			out = append(out, name(d)+dash+name(end))
		case end > d:
			out = append(out, name(d), name(end))
		default:
			out = append(out, name(d))
		}
		d = end
	}
	return out
}

// quartzDayFields resolves the Quartz/AWS rule that exactly one of day-of-month
// and day-of-week is "?". Cron runs when either of the two fits, which needs
// two expressions there.
func quartzDayFields(ce *CronExpr) [][2]string {
	dom, dow := rawField(ce, fkDom, "*"), ce.field(fkDow)
	special := strings.ContainsAny(rawField(ce, fkDow, "*"), "L#") // Quartz forms stay as they are
	day := func() string {
		if special {
			return strings.ToUpper(rawField(ce, fkDow, "*"))
		}
		return quartzDow(dow)
	}
	switch {
	case dow == nil || dow.any:
		return [][2]string{{dom, "?"}}
	case dom == "*":
		return [][2]string{{"?", day()}}
	}
	return [][2]string{{dom, "?"}, {"?", day()}}
}

const twoTriggers = "cron runs when the day of the month OR the day of the week fits — this needs both expressions above."

func toQuartz(ce *CronExpr) (string, []string) {
	if ce.Macro == "@reboot" {
		return "", []string{"Quartz has no @reboot; use an application startup trigger."}
	}
	var notes []string
	sec := "0"
	if ce.HasSec {
		sec = rawField(ce, fkSecond, "0")
	}
	var lines []string
	for _, d := range quartzDayFields(ce) {
		lines = append(lines, strings.Join([]string{sec, rawField(ce, fkMinute, "*"), rawField(ce, fkHour, "*"),
			d[0], rawField(ce, fkMonth, "*"), d[1]}, " "))
	}
	if len(lines) > 1 {
		notes = append(notes, twoTriggers)
	}
	notes = append(notes, "Quartz order: sec min hour day-of-month month day-of-week [year].")
	return strings.Join(lines, "\n"), notes
}

func toK8sCronJob(ce *CronExpr) (string, []string) {
	if ce.Macro == "@reboot" {
		return "", []string{"Kubernetes has no @reboot; use an init container or a Job on startup."}
	}
	var notes []string
	if ce.HasSec {
		notes = append(notes, "Kubernetes CronJob has no seconds field — seconds dropped.")
	}
	sched := standard5(ce)
	y := "apiVersion: batch/v1\n" +
		"kind: CronJob\n" +
		"metadata:\n" +
		"  name: ocg-job\n" +
		"spec:\n" +
		"  schedule: \"" + sched + "\"\n" +
		"  # timeZone: \"UTC\"   # k8s >=1.27 for IANA zones\n" +
		"  concurrencyPolicy: Forbid\n" +
		"  jobTemplate:\n" +
		"    spec:\n" +
		"      template:\n" +
		"        spec:\n" +
		"          restartPolicy: OnFailure\n" +
		"          containers:\n" +
		"            - name: job\n" +
		"              image: busybox:1.36\n" +
		"              command: [\"/bin/sh\", \"-c\", \"echo run\"]"
	notes = append(notes, "Schedules run in the controller timezone (often UTC) unless .spec.timeZone is set.")
	return y, notes
}

func toGitHubActions(ce *CronExpr) (string, []string) {
	if ce.Macro == "@reboot" {
		return "", []string{"GitHub Actions has no @reboot; use push or workflow_dispatch triggers."}
	}
	var notes []string
	if ce.HasSec {
		notes = append(notes, "GitHub Actions cron is 5-field (no seconds) — seconds dropped.")
	}
	sched := standard5(ce)
	y := "on:\n  schedule:\n    - cron: '" + sched + "'"
	notes = append(notes, "Actions cron runs in UTC, may be delayed under load, and should not be shorter than ~5 minutes.")
	return y, notes
}

func toJenkins(ce *CronExpr) (string, []string) {
	if ce.Macro == "@reboot" {
		return "", []string{"Jenkins has no @reboot; use a build trigger or startup hook."}
	}
	var notes []string
	sched := standard5(ce)
	if f := strings.Fields(sched); len(f) == 5 && f[0] != "*" && !strings.ContainsAny(f[0], "*/,-") {
		h := append([]string{"H"}, f[1:]...)
		notes = append(notes, "load-spread form (recommended): "+strings.Join(h, " "))
	}
	notes = append(notes, "Jenkins supports H (hash) to spread load across the window; prefer it over a fixed minute.")
	return sched, notes
}

func toAWSEventBridge(ce *CronExpr) (string, []string) {
	if ce.Macro == "@reboot" {
		return "", []string{"EventBridge has no @reboot; trigger on an instance/boot event instead."}
	}
	var notes []string
	if ce.HasSec {
		notes = append(notes, "EventBridge cron has no seconds field — seconds dropped.")
	}
	var lines []string
	for _, d := range quartzDayFields(ce) {
		lines = append(lines, "cron("+strings.Join([]string{rawField(ce, fkMinute, "*"), rawField(ce, fkHour, "*"),
			d[0], rawField(ce, fkMonth, "*"), d[1], "*"}, " ")+")")
	}
	if len(lines) > 1 {
		notes = append(notes, twoTriggers)
	}
	notes = append(notes, "AWS: cron(Minutes Hours Day-of-month Month Day-of-week Year), UTC.")
	return strings.Join(lines, "\n"), notes
}
