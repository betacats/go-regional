package calendar

import (
	"testing"
	"time"
)

func TestDayRangeUTC(t *testing.T) {
	for _, tc := range []struct{ zone, date, start, end string }{
		{"Asia/Singapore", "2024-02-29", "2024-02-28T16:00:00Z", "2024-02-29T16:00:00Z"},
		{"America/New_York", "2024-03-10", "2024-03-10T05:00:00Z", "2024-03-11T04:00:00Z"},
		{"America/New_York", "2024-11-03", "2024-11-03T04:00:00Z", "2024-11-04T05:00:00Z"},
		{"America/Sao_Paulo", "2018-11-04", "2018-11-04T03:00:00Z", "2018-11-05T02:00:00Z"},
		{"America/Havana", "2024-11-03", "2024-11-03T04:00:00Z", "2024-11-04T05:00:00Z"},
		{"Pacific/Apia", "2011-12-30", "2011-12-30T10:00:00Z", "2011-12-30T10:00:00Z"},
	} {
		t.Run(tc.zone+"/"+tc.date, func(t *testing.T) {
			loc, err := time.LoadLocation(tc.zone)
			if err != nil {
				t.Fatal(err)
			}
			start, end, err := DayRangeUTC(tc.date, loc)
			if err != nil {
				t.Fatal(err)
			}
			if start.Format(time.RFC3339) != tc.start || end.Format(time.RFC3339) != tc.end {
				t.Errorf("got [%v, %v), want [%s, %s)", start, end, tc.start, tc.end)
			}
			if !start.Equal(end) && (DaysBetween(start, end, loc) != 1 || DaysBetween(end, start, loc) != -1) {
				t.Error("adjacent dates must differ by one day")
			}
		})
	}
	if _, _, err := DayRangeUTC("2025-02-29", time.UTC); err == nil {
		t.Fatal("invalid date accepted")
	}
}

func TestTodayRangeUTC(t *testing.T) {
	before := time.Now()
	start, end := TodayRangeUTC(time.UTC)
	if start.After(time.Now()) || !end.After(before) || end.Sub(start) != 24*time.Hour {
		t.Errorf("unexpected UTC range [%v, %v)", start, end)
	}
}
