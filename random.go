package main

import (
	"time"
)

// ---------------------------------------------------------------------------
// Random valid expression generator (for fuzzing / training)
// ---------------------------------------------------------------------------

func randomCron(seed int64) string {
	r := newRNG(seed)
	pick := func(opts []string) string { return opts[r.Intn(len(opts))] }
	min := pick([]string{"*", "0", "*/5", "*/15", "*/30", "0,30", "7", "15", "45"})
	hour := pick([]string{"*", "0", "*/2", "9-17", "0-5", "8", "12", "18", "2,14"})
	dom := pick([]string{"*", "1", "15", "1-7", "*/2", "28"})
	mon := pick([]string{"*", "1", "*/3", "1,4,7,10", "6", "12"})
	dow := pick([]string{"*", "1-5", "0", "0,6", "1", "5"})
	// avoid both DOM+DOW constrained sometimes
	if r.Intn(2) == 0 {
		dom = "*"
	} else {
		dow = "*"
	}
	return buildCron(min, hour, dom, mon, dow)
}

// tiny LCG so we stay stdlib-only without math/rand seeding ceremony
type lcg struct{ s uint64 }

func newRNG(seed int64) *lcg {
	if seed == 0 {
		seed = time.Now().UnixNano()
	}
	return &lcg{uint64(seed)}
}
func (r *lcg) Intn(n int) int {
	r.s = r.s*6364136223846793005 + 1
	return int((r.s >> 33) % uint64(n))
}

func tuiRandom() {
	clear()
	banner()
	n := atoiSafe(prompt("how many (blank=5)"), 5)
	seed := time.Now().UnixNano()
	rows := [][]string{}
	for i := 0; i < n; i++ {
		expr := randomCron(seed + int64(i)*997)
		ce, err := ParseCron(expr, false)
		desc := ""
		if err == nil {
			desc = truncStr(ce.Explain(), 50)
		} else {
			desc = err.Error()
		}
		rows = append(rows, []string{expr, desc})
	}
	table([]string{"EXPR", "EXPLAIN"}, rows)
	pause()
}
