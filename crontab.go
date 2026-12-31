package main

import (
	"path/filepath"
	"strconv"
	"strings"
)

// ---------------------------------------------------------------------------
// Crontab file parser (user crontab format)
// ---------------------------------------------------------------------------

type crontabEntry struct {
	Line    int
	Expr    string
	Command string
	User    string // only in a system crontab
	Comment string
	Env     bool
	Parsed  *CronExpr
	Error   string
}

// systemCrontab says whether the sixth field is a user: /etc/crontab, files of
// cron.d, or a file in which every job names root or a service account there.
func systemCrontab(path, data string) bool {
	if filepath.Base(filepath.Dir(path)) == "cron.d" || filepath.Base(path) == "crontab" {
		return true
	}
	jobs := 0
	for _, ln := range strings.Split(data, "\n") {
		f := strings.Fields(ln)
		at := 5
		if len(f) > 0 && strings.HasPrefix(f[0], "@") {
			at = 1
		}
		if len(f) <= at+1 || strings.HasPrefix(f[0], "#") || strings.Contains(f[0], "=") {
			continue
		}
		jobs++
		switch f[at] {
		case "root", "nobody", "daemon", "www-data", "postgres", "mysql", "list", "man", "backup":
		default:
			return false
		}
	}
	return jobs > 0
}

// dropUser takes the user field out of the jobs of a system crontab.
func dropUser(ents []crontabEntry) []crontabEntry {
	for i := range ents {
		f := strings.Fields(ents[i].Command)
		switch {
		case ents[i].Parsed == nil:
		case len(f) < 2:
			ents[i].Parsed, ents[i].Error = nil, "too few fields (a system crontab names a user before the command)"
		default:
			ents[i].User, ents[i].Command = f[0], strings.TrimSpace(ents[i].Command[len(f[0]):])
		}
	}
	return ents
}

func parseCrontab(data string, quartz bool) []crontabEntry {
	var out []crontabEntry
	for i, ln := range strings.Split(data, "\n") {
		s := strings.TrimSpace(ln)
		if s == "" {
			continue
		}
		if strings.HasPrefix(s, "#") {
			out = append(out, crontabEntry{Line: i + 1, Comment: s})
			continue
		}
		if strings.Contains(s, "=") && !strings.ContainsAny(s[:strings.IndexByte(s, '=')], " \t") {
			out = append(out, crontabEntry{Line: i + 1, Expr: s, Env: true})
			continue
		}
		fields := strings.Fields(s)
		minFields := 6
		if strings.HasPrefix(fields[0], "@") {
			// an @macro replaces the five time fields, so "@daily cmd" is complete
			minFields = 2
		}
		if len(fields) < minFields {
			out = append(out, crontabEntry{Line: i + 1, Expr: s, Error: "too few fields"})
			continue
		}
		// @macros
		expr, cmd := "", ""
		if strings.HasPrefix(fields[0], "@") {
			expr = fields[0]
			cmd = strings.Join(fields[1:], " ")
		} else if quartz && len(fields) >= 7 && isCronToken(fields[0]) && isCronToken(fields[5]) {
			// 6-field (with-seconds) form — only trusted under Quartz/extended parsing,
			// since classic Vixie/system crontabs are always 5-field + command.
			expr = strings.Join(fields[:6], " ")
			cmd = strings.Join(fields[6:], " ")
		} else {
			expr = strings.Join(fields[:5], " ")
			cmd = strings.Join(fields[5:], " ")
		}
		ent := crontabEntry{Line: i + 1, Expr: expr, Command: cmd}
		ce, err := ParseCron(expr, quartz)
		if err != nil {
			ent.Error = err.Error()
		} else {
			ent.Parsed = ce
		}
		out = append(out, ent)
	}
	return out
}

func isIntish(s string) bool {
	if s == "*" || strings.ContainsAny(s, ",-/") {
		return true
	}
	_, err := strconv.Atoi(s)
	return err == nil
}

// isCronToken reports whether s looks like a single cron field token (not a
// command). It rejects paths and words so the 5-vs-6-field heuristic is safe.
func isCronToken(s string) bool {
	if s == "" || s[0] == '/' || s[0] == '.' {
		return false
	}
	hasCore := false
	for _, c := range s {
		switch {
		case c >= '0' && c <= '9', c == '*', c == '?':
			hasCore = true
		case c == ',' || c == '-' || c == '/' || c == '#':
		case c >= 'A' && c <= 'Z', c >= 'a' && c <= 'z':
		default:
			return false
		}
	}
	return hasCore
}
