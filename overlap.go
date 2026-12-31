package main

import (
	"fmt"
	"sort"
	"time"
)

// ---------------------------------------------------------------------------
// Overlap / conflict detection between multiple expressions
// ---------------------------------------------------------------------------

func findOverlaps(exprs []*CronExpr, window time.Duration, loc *time.Location) [][2]int {
	type hit struct {
		t time.Time
		i int
	}
	var hits []hit
	start := time.Now()
	for i, ce := range exprs {
		for _, t := range ce.NextN(start, 200, loc) {
			if t.Sub(start) > window {
				break
			}
			hits = append(hits, hit{t, i})
		}
	}
	sort.Slice(hits, func(a, b int) bool { return hits[a].t.Before(hits[b].t) })
	seen := map[[2]int]bool{}
	var pairs [][2]int
	for i := 0; i < len(hits); i++ {
		for j := i + 1; j < len(hits) && hits[j].t.Equal(hits[i].t); j++ {
			a, b := hits[i].i, hits[j].i
			if a > b {
				a, b = b, a
			}
			key := [2]int{a, b}
			if a != b && !seen[key] {
				seen[key] = true
				pairs = append(pairs, key)
			}
		}
	}
	return pairs
}

func tuiOverlap() {
	clear()
	banner()
	info("enter expressions one per line; empty line to finish")
	var exprs []*CronExpr
	var raws []string
	for {
		s := prompt(fmt.Sprintf("expr #%d", len(exprs)+1))
		if s == "" {
			break
		}
		ce, err := ParseCron(s, false)
		if err != nil {
			errMsg(err.Error())
			continue
		}
		exprs = append(exprs, ce)
		raws = append(raws, s)
	}
	if len(exprs) < 2 {
		warnMsg("need at least 2 expressions")
		pause()
		return
	}
	pairs := findOverlaps(exprs, 7*24*time.Hour, time.Local)
	if len(pairs) == 0 {
		okMsg("no simultaneous firings in the next 7 days")
	} else {
		for _, p := range pairs {
			warnMsg(fmt.Sprintf("overlap: %q  ↔  %q", raws[p[0]], raws[p[1]]))
		}
	}
	pause()
}
