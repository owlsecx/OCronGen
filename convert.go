package main

import (
	"strconv"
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

func quartzDow(s string, notes *[]string) string {
	if strings.ContainsAny(s, "/-,") {
		*notes = append(*notes, "day-of-week '"+s+"' kept verbatim — verify Quartz numbering (1=SUN..7=SAT).")
		return s
	}
	if v, err := strconv.Atoi(s); err == nil {
		return strconv.Itoa((v % 7) + 1) // cron 0-6 (SUN=0) → Quartz 1-7 (SUN=1)
	}
	return strings.ToUpper(s)
}

// quartzDayFields resolves the Quartz/AWS "exactly one of DOM/DOW is ?" rule.
func quartzDayFields(dom, dow string, notes *[]string) (string, string) {
	switch {
	case dom == "*" && dow == "*":
		return "*", "?"
	case dom != "*" && dow == "*":
		return dom, "?"
	case dom == "*" && dow != "*":
		return "?", quartzDow(dow, notes)
	default:
		*notes = append(*notes, "cannot OR day-of-month and day-of-week — set day-of-week to '?' and kept day-of-month.")
		return dom, "?"
	}
}

func toQuartz(ce *CronExpr) (string, []string) {
	if ce.Macro == "@reboot" {
		return "", []string{"Quartz has no @reboot; use an application startup trigger."}
	}
	var notes []string
	sec := "0"
	if ce.HasSec {
		sec = rawField(ce, fkSecond, "0")
	}
	dom, dow := quartzDayFields(rawField(ce, fkDom, "*"), rawField(ce, fkDow, "*"), &notes)
	expr := strings.Join([]string{sec, rawField(ce, fkMinute, "*"), rawField(ce, fkHour, "*"),
		dom, rawField(ce, fkMonth, "*"), dow}, " ")
	notes = append(notes, "Quartz order: sec min hour day-of-month month day-of-week [year]; DOW is 1=SUN..7=SAT.")
	return expr, notes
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
	dom, dow := quartzDayFields(rawField(ce, fkDom, "*"), rawField(ce, fkDow, "*"), &notes)
	expr := "cron(" + strings.Join([]string{rawField(ce, fkMinute, "*"), rawField(ce, fkHour, "*"),
		dom, rawField(ce, fkMonth, "*"), dow, "*"}, " ") + ")"
	notes = append(notes, "AWS: cron(Minutes Hours Day-of-month Month Day-of-week Year), UTC, DOW 1=SUN..7=SAT.")
	return expr, notes
}
