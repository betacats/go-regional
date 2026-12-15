// Package calendar 按门店当地自然日计算 UTC 查询区间。
package calendar

import (
	"time"
	_ "time/tzdata"
)

// DayRangeUTC 返回本地日期 [当天开始, 次日开始) 的 UTC 区间。
// date 为 YYYY-MM-DD，loc 使用门店的 IANA 时区。
func DayRangeUTC(date string, loc *time.Location) (start, end time.Time, err error) {
	day, err := time.Parse(time.DateOnly, date)
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	start, end = dayRange(day, loc)
	return start, end, nil
}

// 用 UTC 零点表示当地日历上的年月日，避免在跳过午夜的时区先构造一个无效时间。
func localDate(at time.Time, loc *time.Location) time.Time {
	y, m, d := at.In(loc).Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

func dayRange(day time.Time, loc *time.Location) (time.Time, time.Time) {
	return dayStart(day, loc), dayStart(day.AddDate(0, 0, 1), loc)
}

// dayStart 从可能覆盖该日期的第一个时区区段开始查找。
// 午夜被跳过时取当天第一个有效时刻，午夜重复时取第一次，整日跳过则区间为空。
func dayStart(day time.Time, loc *time.Location) time.Time {
	for at := day.Add(-24 * time.Hour); ; {
		local := at.In(loc)
		_, offset := local.Zone()
		_, until := local.ZoneBounds()
		start := day.Add(-time.Duration(offset) * time.Second)
		if start.Before(at) {
			return at
		}
		if until.IsZero() || start.Before(until) {
			return start
		}
		at = until.UTC()
	}
}

// TodayRangeUTC 按门店日期取今天的 UTC 区间。
func TodayRangeUTC(loc *time.Location) (start, end time.Time) {
	return dayRange(localDate(time.Now(), loc), loc)
}

// DaysBetween 按当地日历日期相减，不受夏令时影响。传入相邻两天的零点返回 1。
func DaysBetween(start, end time.Time, loc *time.Location) int {
	return int((localDate(end, loc).Unix() - localDate(start, loc).Unix()) / 86400)
}
