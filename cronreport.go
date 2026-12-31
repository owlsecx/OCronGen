package main

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// ---------------------------------------------------------------------------
// Report builder
// ---------------------------------------------------------------------------

func buildReport(ce *CronExpr, loc *time.Location, nextN int, from time.Time) *Report {
	r := newReport(ce.Raw)
	r.Stats = append(r.Stats, KV{"expression", ce.Raw})
	if ce.Macro != "" {
		r.Stats = append(r.Stats, KV{"macro", ce.Macro})
	}
	r.Stats = append(r.Stats, KV{"fields", strconv.Itoa(len(ce.Fields))})
	r.Stats = append(r.Stats, KV{"has_seconds", boolStr(ce.HasSec)})
	r.Stats = append(r.Stats, KV{"timezone", loc.String()})
	r.Stats = append(r.Stats, KV{"human", ce.Explain()})
	freq := ce.FrequencyEstimate()
	r.Stats = append(r.Stats, KV{"est_runs_per_day", fmt.Sprintf("%.1f", freq)}, KV{"frequency_label", describeFrequency(freq)})
	if isBusinessHoursOnly(ce) {
		r.Stats = append(r.Stats, KV{"business_hours_only", "yes"})
	}
	r.Stats = append(r.Stats, KV{"next_run", nextRunOrNever(ce, loc, from)})
	if runs1 := ce.NextN(from, 1, loc); len(runs1) > 0 {
		r.Stats = append(r.Stats, KV{"time_to_next", humanDuration(runs1[0].Sub(from))})
	}
	r.Stats = append(r.Stats, KV{"est_runs_per_week", fmt.Sprintf("%.0f", runsPerWeek(ce))})
	r.Stats = append(r.Stats, KV{"est_runs_per_year", fmt.Sprintf("%.0f", runsPerYear(ce))})
	r.Stats = append(r.Stats, KV{"minute_cardinality", strconv.Itoa(fieldCardinality(ce, fkMinute))})
	r.Stats = append(r.Stats, KV{"warning_count", strconv.Itoa(warningCount(ce))})

	if freq > 1440 {
		r.Findings = append(r.Findings, Finding{ID: "CRON-HIGHFREQ", Title: "Extremely high schedule frequency",
			Severity: "HIGH", Category: "availability", Score: 7.0, ATTCK: []string{"T1053.003"},
			Description: fmt.Sprintf("Estimated ~%.0f runs/day; may overwhelm the target or fill logs.", freq),
			Remediation: "Reduce frequency or add locking (flock) to prevent overlap."})
	} else if freq > 288 {
		r.Findings = append(r.Findings, Finding{ID: "CRON-MEDFREQ", Title: "High schedule frequency",
			Severity: "MEDIUM", Category: "availability", Score: 4.0,
			Description: fmt.Sprintf("Estimated ~%.0f runs/day.", freq)})
	}
	for _, w := range ce.Warnings {
		sev := "LOW"
		if strings.Contains(w, "never fires") {
			sev = "HIGH"
		} else if strings.Contains(w, "every minute") || strings.Contains(w, "high frequency") {
			sev = "MEDIUM"
		}
		r.Findings = append(r.Findings, Finding{ID: "CRON-ANOMALY", Title: "Schedule anomaly",
			Severity: sev, Category: "schedule", Score: float64(sevRank(sev)) * 1.5,
			Description: w, ATTCK: []string{"T1053.003"}})
	}
	if nextN > 0 && ce.Macro != "@reboot" {
		runs := ce.NextN(from, nextN, loc)
		for i, t := range runs {
			r.Stats = append(r.Stats, KV{fmt.Sprintf("next_%d", i+1), t.Format("2006-01-02 15:04:05 MST")})
		}
		if len(runs) == 0 {
			r.Findings = append(r.Findings, Finding{ID: "CRON-NO-NEXT", Title: "No upcoming runs in search window",
				Severity: "HIGH", Category: "schedule", Score: 7.0,
				Description: "Next-N search found no matching times in 5 years — expression is likely impossible."})
		}
	}
	if nextN > 0 && loc != time.UTC && ce.Macro != "@reboot" {
		for _, w := range dstWarnings(ce, loc, from) {
			if strings.Contains(w, "SKIPPED") || strings.Contains(w, "TWICE") {
				r.Notes = append(r.Notes, "DST: "+strings.TrimSpace(w))
			}
		}
	}
	if len(r.Findings) == 0 {
		r.Findings = append(r.Findings, Finding{ID: "CRON-OK", Title: "Schedule looks healthy", Severity: "INFO", Category: "schedule", Score: 0, Description: ce.Explain()})
	}
	return r
}

func boolStr(b bool) string {
	if b {
		return "yes"
	}
	return "no"
}

func hasJobs(entries []crontabEntry) bool {
	for _, e := range entries {
		if e.Parsed != nil {
			return true
		}
	}
	return false
}

func crontabReport(entries []crontabEntry, loc *time.Location) *Report {
	r := newReport("crontab")
	jobs, env, comments, errs := 0, 0, 0, 0
	var totalFreq float64
	for _, e := range entries {
		switch {
		case e.Comment != "":
			comments++
		case e.Env:
			env++
		case e.Error != "":
			errs++
			r.Findings = append(r.Findings, Finding{ID: "CRON-PARSE-ERR", Title: "Unparseable crontab line",
				Severity: "MEDIUM", Category: "data-quality", Score: 4.0,
				Description: e.Error, Location: fmt.Sprintf("line %d", e.Line), Evidence: e.Expr})
		case e.Parsed != nil:
			jobs++
			totalFreq += e.Parsed.FrequencyEstimate()
			sub := buildReport(e.Parsed, loc, 0, time.Now())
			for _, f := range sub.Findings {
				if f.Severity == "INFO" {
					continue
				}
				f.Location = fmt.Sprintf("line %d: %s", e.Line, truncStr(e.Command, 40))
				r.Findings = append(r.Findings, f)
			}
			// command security heuristics (shared audit engine)
			r.Findings = append(r.Findings, auditCommand(e.Command, e.Line)...)
		}
	}
	r.Stats = append(r.Stats,
		KV{"jobs", strconv.Itoa(jobs)},
		KV{"env_vars", strconv.Itoa(env)},
		KV{"comments", strconv.Itoa(comments)},
		KV{"errors", strconv.Itoa(errs)},
		KV{"combined_runs_per_day", fmt.Sprintf("%.1f", totalFreq)},
	)
	return r
}
