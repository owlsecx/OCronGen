<h1 align="center">🦉 OCronGen</h1>

<p align="center"><b>Cron Builder / Validator / Explainer</b><br/>
Build · Validate · Explain · Next-Runs · Audit · Convert · Grade</p>

<p align="center">
  <img src="https://img.shields.io/badge/Platform-Linux-0a0a0a?style=flat-square&labelColor=b30000"/>
  <img src="https://img.shields.io/badge/Category-OCore-0a0a0a?style=flat-square&labelColor=b30000"/>
  <img src="https://img.shields.io/badge/License-GPL--3.0--only-0a0a0a?style=flat-square&labelColor=b30000"/>
  <img src="https://img.shields.io/badge/Go-1.22%2B-0a0a0a?style=flat-square&labelColor=b30000"/>
  <img src="https://img.shields.io/badge/OwlSec-Toolkit-0a0a0a?style=flat-square&labelColor=b30000"/>
  <img src="https://img.shields.io/badge/Version-2.0.0-0a0a0a?style=flat-square&labelColor=b30000"/>
</p>

<p align="center">
  <a href="https://github.com/owlsecx/OCronGen/releases/tag/v2.0.0"><b>⬇️ Download v2.0.0</b></a> ·
  <a href="https://owlsec.org"><b>owlsec.org</b></a>
</p>

---

> ⚠️ **AUTHORISED USE ONLY** — Audit only crontabs and systems you own or have
> explicit written permission to review. Unauthorised use is illegal.

---

## 📌 Overview

> 🔓 **OCronGen is fully open source.** The complete source code is published in
> this repository under the GNU GPL-3.0. Nothing is hidden: read it, build it, audit it.

OCronGen is an offline cron toolbox written in Go. It parses standard 5-field
cron, 6-field cron with seconds, Quartz specials (`L`, `W`, `#`, `?`) and the
`@macros`, explains an expression in plain English, and calculates the next or
previous run times in any timezone. It audits whole crontab files for risky
commands, grades every schedule from A+ to F, converts schedules to systemd,
Kubernetes, GitHub Actions, Jenkins, AWS EventBridge and Quartz, and exports
reports as txt, Markdown, JSON, CSV or SARIF. Everything runs from an
interactive menu, or straight from the command line for scripts and CI.

---

## 💭 Why I built this

Cron is everywhere and almost nobody reads it twice. A schedule that "looks
right" can skip a day in February, fire twice when the clocks change, or hide a
`curl | sh` in a forgotten crontab line. I wanted one small tool that answers
the questions I kept asking — *when does this really run, what does it mean,
and is anything in this crontab dangerous?* — without a browser, an account or
a network connection. That is OCronGen.

— Khaled.s.Haddad

---

## ✨ Features

- **Parser** for 5-field and 6-field (with seconds) cron, names such as
  `MON-FRI` / `JAN`, steps, ranges, lists, `@macros`, and Quartz `L` / `W` / `#` / `?`
- **Plain-English explainer** and anomaly checks (impossible dates such as Feb 31,
  very high frequency, overnight-only schedules)
- **Next / previous N runs** in any IANA timezone
- **Posture grading** from A+ to F, with MITRE ATT&CK (T1053.003) tagging
- **Crontab auditor** — flags `curl | sh`, cleartext `http://` downloads, base64 or
  obfuscated execution, reverse shells, `chmod 777`, destructive `rm -rf`,
  hard-coded secrets, relative command paths and missing output redirects
- **Converters** — systemd `OnCalendar=`, Quartz, Kubernetes `CronJob`, GitHub
  Actions, Jenkins and AWS EventBridge
- **Lint / normalise** to the shortest canonical expression
- **DST analysis** — runs that are skipped or repeated when the clocks change
- **Range counting**, point-in-time check (`--at`), inter-run gap statistics and an
  ASCII calendar heatmap
- **Overlap detection** between several expressions, field-by-field diff and a
  holiday-skip advisor
- **20+ templates**, a random-expression generator and a built-in validation corpus
- **Reports** as `txt`, `md`, `json`, `csv` or `sarif`
- **Interactive menu** with 22 options and an in-app help page
- Standard library only — no third-party modules, a single static binary
- **HTML report** — one self-contained page, the ending of `--output` decides the format
- **System crontabs** — the user field of `/etc/crontab` and `cron.d` is recognised (`--system` forces it)
- **Same days everywhere** — Quartz and AWS get the days by name, systemd gets lists, ranges and steps

---

## ⚙️ Requirements

- **Linux**
- From source: Go 1.22 or newer (standard library only)

---

## 📥 Install / Download

**Prebuilt Linux x86-64 binary** — download `OCronGen` from the
[v2.0.0 release](https://github.com/owlsecx/OCronGen/releases/tag/v2.0.0):

```bash
chmod +x OCronGen
./OCronGen
```

**From source:**

```bash
git clone https://github.com/owlsecx/OCronGen.git
cd OCronGen
go build -o OCronGen .
./OCronGen
# or install it into your Go bin directory:
go install github.com/owlsecx/OCronGen@latest
```

---

## 🚀 Usage

Launch `OCronGen` with no arguments for the interactive menu, or drive it from
the command line:

```bash
# explain an expression and show the next 5 runs in New York time
OCronGen --expr '*/5 9-17 * * 1-5' --next 5 --tz America/New_York

# use a named template and export JSON
OCronGen --template nightly-backup --format json

# audit a crontab file and write a SARIF report
OCronGen --crontab /etc/crontab --format sarif --output cron.sarif

# convert to a Kubernetes CronJob
OCronGen --expr '0 9 * * 1-5' --convert k8s

# does it fire at this moment? (exit 0 = yes, 1 = no)
OCronGen --expr '0 0 * * *' --at 2026-03-14T00:00:00Z

# check daylight-saving risks for a timezone
OCronGen --expr '30 2 * * *' --tz America/New_York --dst

OCronGen --crontab /etc/crontab --output cron.html      # page with all findings
```

Run `OCronGen --help` for every flag.

---

## 🗂️ Project layout

```
main.go          command-line entry point & flag handling
ui.go            terminal colours, banner, prompts and tables
report.go        finding model, A+..F grading and txt/md/json/csv/sarif export
util.go          hex dump, entropy, formatting and text helpers
mitre.go         MITRE ATT&CK and CWE reference tables
parser.go        cron expression parser (5/6-field, macros, Quartz)
schedule.go      matching and next / previous run calculation
explain.go       plain-English explainer
anomaly.go       anomaly checks and frequency estimate
templates.go     builder helpers and schedule templates
crontab.go       crontab file parser
cronreport.go    report builders for expressions and crontabs
timeutil.go      time parsing, range counting and duration helpers
lint.go          linting and normalisation
dst.go           daylight-saving analysis
convert.go       systemd / Quartz / k8s / Actions / Jenkins / AWS converters
audit.go         crontab command security audit
stats.go         gap statistics, calendar heatmap, systemd and diff
corpus.go        extra templates, holiday advice and validation corpus
overlap.go       overlap detection between expressions
random.go        random expression generator
fieldref.go      field reference screen
tui.go           interactive menu and main screens
tui_tools.go     converter, range, lint and DST screens
help.go          in-app help pages
selftest.go      demo and built-in self-tests
html.go, htmlreport.go   HTML report
```

---

## 🔍 Transparency

OCronGen is fully open source: the complete code is in this repository, so you can
read exactly what it does. **No telemetry, no analytics, no licence check-in.**
It never contacts the network and uses only the Go standard library; it reads the
expressions and crontab files you give it, and writes a report only when you ask
for one. Verify it yourself — read `parser.go` and `audit.go`.

Release signing, GPL compliance and vulnerability reporting:
[**TRUST.md**](https://github.com/owlsecx/owl-os/blob/main/TRUST.md)

---

## 🤝 Feedback and security

Report suspected vulnerabilities privately to **team@owlsec.org**. See the [security policy](https://github.com/owlsecx/owl-os/blob/main/SECURITY.md).

For non-security bugs and suggestions, [open an issue](https://github.com/owlsecx/OCronGen/issues). Pull requests are welcome.

---

## 📦 Part of OwlSec Toolkit

This tool is part of the [OwlSec collection](https://github.com/owlsecx/owl-os#tools) of 313 open-source tools. [Owl OS 1.0 Security Core](https://owlsec.org) includes 275+ original tools and 100+ industry-standard tools.

🔗 [owlsec.org](https://owlsec.org)

---

## ©️ License

© 2026 Khaled.s.Haddad / Owlsec LLC

Released under the [GNU General Public License v3.0 only](LICENSE) (SPDX: `GPL-3.0-only`).
