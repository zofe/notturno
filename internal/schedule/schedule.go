package schedule

// Timers: "every 30m", "every 3h", "every 1d", "daily 08:00", "every 2h 08:00-21:00" (only inside the window,
// aligned to its start: 08:00, 10:00 … 20:00).

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var (
	reEvery  = regexp.MustCompile(`^every\s+(\d+)\s*([mhd])(?:\s+(\d{1,2}):(\d{2})-(\d{1,2}):(\d{2}))?$`)
	reDaily  = regexp.MustCompile(`^daily\s+(\d{1,2}):(\d{2})$`)
	unitDurs = map[string]time.Duration{"m": time.Minute, "h": time.Hour, "d": 24 * time.Hour}
)

func ValidSpec(spec string) error {
	_, err := NextFire(spec, time.Now())
	return err
}

// NextFire: the first time strictly after `after` when the timer fires.
func NextFire(spec string, after time.Time) (time.Time, error) {
	spec = strings.ToLower(strings.TrimSpace(spec))
	if m := reDaily.FindStringSubmatch(spec); m != nil {
		h, _ := strconv.Atoi(m[1])
		mi, _ := strconv.Atoi(m[2])
		if h > 23 || mi > 59 {
			return time.Time{}, fmt.Errorf("bad time in %q", spec)
		}
		t := time.Date(after.Year(), after.Month(), after.Day(), h, mi, 0, 0, after.Location())
		if !t.After(after) {
			t = t.AddDate(0, 0, 1)
		}
		return t, nil
	}
	m := reEvery.FindStringSubmatch(spec)
	if m == nil {
		return time.Time{}, fmt.Errorf("unknown timer %q: use 'every 3h', 'daily 08:00' or 'every 2h 08:00-21:00'", spec)
	}
	n, _ := strconv.Atoi(m[1])
	step := time.Duration(n) * unitDurs[m[2]]
	if step < time.Minute {
		return time.Time{}, fmt.Errorf("timer %q too frequent", spec)
	}
	if m[3] == "" {
		return after.Truncate(time.Minute).Add(step), nil
	}
	h1, _ := strconv.Atoi(m[3])
	m1, _ := strconv.Atoi(m[4])
	h2, _ := strconv.Atoi(m[5])
	m2, _ := strconv.Atoi(m[6])
	for day := -1; day < 3; day++ { // from yesterday: a window across midnight may still be open
		d := after.AddDate(0, 0, day)
		start := time.Date(d.Year(), d.Month(), d.Day(), h1, m1, 0, 0, after.Location())
		end := time.Date(d.Year(), d.Month(), d.Day(), h2, m2, 0, 0, after.Location())
		if !end.After(start) { // 22:00-07:00: the window ends the next morning
			end = end.AddDate(0, 0, 1)
		}
		for t := start; !t.After(end); t = t.Add(step) {
			if t.After(after) {
				return t, nil
			}
		}
	}
	return time.Time{}, fmt.Errorf("empty window in %q", spec)
}
