package main

import (
	"fmt"
	"strings"
)

// ---- command security audit (used by crontab auditing) ------------------

func containsAny(s string, subs ...string) bool {
	for _, x := range subs {
		if strings.Contains(s, x) {
			return true
		}
	}
	return false
}

func firstToken(cmd string) string {
	f := strings.Fields(strings.TrimSpace(cmd))
	if len(f) == 0 {
		return ""
	}
	// skip a leading inline env assignment (FOO=bar cmd)
	if strings.Contains(f[0], "=") && !strings.HasPrefix(f[0], "/") {
		if len(f) > 1 {
			return f[1]
		}
		return ""
	}
	return f[0]
}

func isShellBuiltinish(s string) bool {
	switch s {
	case "cd", "echo", "test", "[", "export", "source", ".", "set", "unset",
		"umask", "wait", "true", "false", "sleep", "exec", "eval", "read":
		return true
	}
	return false
}

// auditCommand runs defensive heuristics over a scheduled command line.
func auditCommand(cmd string, lineNo int) []Finding {
	cmd = strings.TrimSpace(cmd)
	if cmd == "" {
		return nil
	}
	var fs []Finding
	loc := fmt.Sprintf("line %d", lineNo)
	ev := truncStr(cmd, 90)
	low := strings.ToLower(cmd)
	add := func(id, title, sev, cat string, score float64, attck []string, cwe, desc string) {
		fs = append(fs, Finding{ID: id, Title: title, Severity: sev, Category: cat, Score: score,
			ATTCK: attck, CWE: cwe, Description: desc, Location: loc, Evidence: ev})
	}
	pipeShell := containsAny(low, "| sh", "|sh", "| bash", "|bash", "|/bin/sh", "| /bin/sh")

	if containsAny(low, "curl ", "wget ") && strings.Contains(low, "http://") {
		add("CRON-CLEARTEXT-FETCH", "Scheduled download over cleartext HTTP", "MEDIUM", "supply-chain",
			5.0, []string{"T1105"}, "CWE-319",
			"Job fetches content via http:// — susceptible to MITM content/code tampering.")
	}
	if pipeShell && containsAny(low, "curl", "wget", "fetch ") {
		add("CRON-CURL-PIPE-SH", "Remote script piped straight into a shell", "HIGH", "supply-chain",
			8.0, []string{"T1059.004", "T1105"}, "CWE-494",
			"The curl|sh pattern executes downloaded content unverified — full RCE if the source or transport is compromised.")
	} else if pipeShell {
		add("CRON-PIPE-SH", "Output piped into a shell interpreter", "MEDIUM", "execution",
			5.0, []string{"T1059.004"}, "",
			"Piping data into sh/bash can execute attacker-influenced content.")
	}
	if containsAny(low, "base64 -d", "base64 --decode", "| base64") && (pipeShell || strings.Contains(low, "eval")) {
		add("CRON-OBFUSCATED-EXEC", "Base64-decoded content executed", "HIGH", "execution",
			7.5, []string{"T1027", "T1059.004"}, "",
			"Base64 decoding feeding a shell/eval is a common obfuscation for malicious payloads.")
	}
	if containsAny(low, "/dev/tcp/", "nc -e", "ncat -e", "exec 5<>") {
		add("CRON-REVERSE-SHELL", "Possible reverse-shell pattern", "CRITICAL", "execution",
			9.5, []string{"T1059.004", "T1071"}, "",
			"Command resembles a reverse shell (/dev/tcp, nc -e, fd redirection).")
	}
	if containsAny(low, "chmod 777", "chmod -r 777", "chmod 0777") {
		add("CRON-CHMOD777", "World-writable permissions set on a schedule", "HIGH", "permissions",
			7.0, []string{"T1222.002"}, "CWE-732",
			"chmod 777 grants world write/execute; resetting it on a schedule defeats hardening.")
	}
	if strings.Contains(low, "rm -rf /") && !containsAny(low, "rm -rf ./", "rm -rf /tmp", "rm -rf \"$") {
		add("CRON-DESTRUCTIVE-RM", "Destructive recursive delete", "HIGH", "integrity",
			7.5, []string{"T1485"}, "",
			"Scheduled 'rm -rf /…' can irreversibly destroy data if a path variable is empty/unset.")
	}
	if strings.Contains(cmd, "AKIA") || strings.Contains(cmd, "-----BEGIN") ||
		containsAny(low, "password=", "passwd=", "token=", "secret=", "apikey=", "api_key=", "aws_secret") {
		add("CRON-HARDCODED-SECRET", "Hard-coded credential/secret in command", "HIGH", "secrets",
			7.0, []string{"T1552.001"}, "CWE-798",
			"Secrets embedded in a crontab leak via ps, logs, and world-readable process state.")
	}
	if !strings.ContainsAny(cmd, ">") && !strings.Contains(cmd, "2>") && !strings.Contains(low, "mailto") {
		add("CRON-NO-REDIRECT", "No output redirection", "INFO", "hygiene",
			0.5, nil, "",
			"Job output is emailed to the owner by default; redirect to a log (>> file 2>&1) to avoid mail spam and capture errors.")
	}
	if ft := firstToken(cmd); ft != "" && !strings.HasPrefix(ft, "/") &&
		!strings.HasPrefix(ft, "@") && !isShellBuiltinish(ft) {
		add("CRON-RELATIVE-PATH", "Command uses a relative / PATH-resolved binary", "LOW", "integrity",
			2.0, []string{"T1574"}, "CWE-426",
			"cron runs with a minimal PATH; a relative command name is ambiguous and PATH-hijackable — use an absolute path.")
	}
	return fs
}
