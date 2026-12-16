package schedule

import (
	"testing"
	"time"
)

func TestTimers(t *testing.T) {
	at := time.Date(2026, 12, 10, 14, 20, 0, 0, time.Local)
	cases := map[string]string{
		"every 30m":            "2026-12-10 14:50",
		"every 3h":             "2026-12-10 17:20",
		"daily 08:00":          "2026-12-11 08:00",
		"daily 15:00":          "2026-12-10 15:00",
		"every 3h 08:00-21:00": "2026-12-10 17:00",
		"every 2h 08:00-12:00": "2026-12-11 08:00",
		"every 3h 22:00-07:00": "2026-12-10 22:00", // across midnight
	}
	for spec, want := range cases {
		got, err := NextFire(spec, at)
		if err != nil || got.Format("2006-01-02 15:04") != want {
			t.Errorf("%s: got %v %v, want %s", spec, got, err, want)
		}
	}
	night := map[string]string{ // inside a window across midnight
		"2026-12-11 00:30": "2026-12-11 01:00",
		"2026-12-11 06:59": "2026-12-11 07:00", // the end is included, as in 08:00-21:00
		"2026-12-11 07:00": "2026-12-11 22:00",
	}
	for from, want := range night {
		f, _ := time.ParseInLocation("2006-01-02 15:04", from, time.Local)
		got, err := NextFire("every 3h 22:00-07:00", f)
		if err != nil || got.Format("2006-01-02 15:04") != want {
			t.Errorf("night from %s: got %v %v, want %s", from, got, err, want)
		}
	}
	for _, bad := range []string{"often", "every 0m", "daily 25:00"} {
		if _, err := NextFire(bad, at); err == nil {
			t.Errorf("%s should fail", bad)
		}
	}
}

// ----------------------------------------------------------------------------- runs
