package companion

import (
	"errors"
	"fmt"
	"time"
	_ "time/tzdata"
)

type Schedule struct {
	Frequency string `json:"frequency"`
	At        string `json:"at,omitempty"`
	Time      string `json:"time,omitempty"`
	Interval  int    `json:"interval,omitempty"`
	Weekdays  []int  `json:"weekdays,omitempty"`
	Day       int    `json:"day,omitempty"`
	Anchor    string `json:"anchor,omitempty"`
}

func (v *Schedule) Validate(zone string, now time.Time) error {
	loc, err := time.LoadLocation(zone)
	if err != nil {
		return errors.New("无效的 IANA 时区")
	}
	if v.Interval == 0 {
		v.Interval = 1
	}
	if v.Interval < 1 || v.Interval > 365 {
		return errors.New("重复间隔须为 1–365")
	}
	switch v.Frequency {
	case "once":
		if _, err := time.Parse(time.RFC3339, v.At); err != nil {
			return errors.New("一次提醒须提供包含时区偏移的 RFC3339 时间")
		}
	case "daily", "weekly", "monthly":
		if _, err := time.Parse("15:04", v.Time); err != nil {
			return errors.New("重复提醒须提供 HH:mm 时刻")
		}
		if v.Anchor == "" {
			v.Anchor = now.In(loc).Format("2006-01-02")
		}
		if _, err := time.Parse("2006-01-02", v.Anchor); err != nil {
			return errors.New("重复开始日期无效")
		}
		if v.Frequency == "weekly" {
			if len(v.Weekdays) == 0 || len(v.Weekdays) > 7 {
				return errors.New("每周提醒须选择星期，0 为周日")
			}
			seen := map[int]bool{}
			for _, d := range v.Weekdays {
				if d < 0 || d > 6 || seen[d] {
					return errors.New("重复星期无效或重复")
				}
				seen[d] = true
			}
		}
		if v.Frequency == "monthly" && (v.Day < 1 || v.Day > 31 || v.Interval > 12) {
			return errors.New("每月日期须为 1–31，间隔最多 12 个月")
		}
	case "event":
	default:
		return errors.New("重复规则须为 once、daily、weekly、monthly 或 event")
	}
	return nil
}

// 按本地年月日计算日期序号，避免夏令时切换导致相邻两个自然日相差不足或超过二十四小时。
func dateOrdinal(t time.Time) int64 {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC).Unix() / 86400
}

// 从本地钟表时间反查实际时刻，跳过不存在的时间，重复出现的时间只选第一次。
// A nonexistent local clock time is skipped. A repeated DST clock time fires once,
// at its first occurrence, rather than adding 24 hours to the previous UTC instant.
func wallTime(day time.Time, clock string, loc *time.Location) time.Time {
	parsed, _ := time.Parse("15:04", clock)
	y, m, d := day.Date()
	candidate := time.Date(y, m, d, parsed.Hour(), parsed.Minute(), 0, 0, loc)
	for t := candidate.Add(-3 * time.Hour); !t.After(candidate.Add(3 * time.Hour)); t = t.Add(time.Minute) {
		local := t.In(loc)
		if local.Year() == y && local.Month() == m && local.Day() == d && local.Hour() == parsed.Hour() && local.Minute() == parsed.Minute() {
			return t
		}
	}
	return time.Time{}
}

// Next 按指定时区推算给定时刻之后的触发时间，重复计划以当地日历为准。
func (v Schedule) Next(after time.Time, zone string) (time.Time, error) {
	loc, err := time.LoadLocation(zone)
	if err != nil {
		return time.Time{}, err
	}
	if v.Frequency == "once" {
		t, err := time.Parse(time.RFC3339, v.At)
		if err != nil {
			return time.Time{}, err
		}
		if t.After(after) {
			return t.UTC(), nil
		}
		return time.Time{}, nil
	}
	if v.Frequency == "event" {
		return time.Time{}, nil
	}
	anchor, err := time.ParseInLocation("2006-01-02", v.Anchor, loc)
	if err != nil {
		return time.Time{}, err
	}
	start := after.In(loc)
	day := time.Date(start.Year(), start.Month(), start.Day(), 12, 0, 0, 0, loc)
	interval := max(v.Interval, 1)
	for range 3700 {
		days := dateOrdinal(day) - dateOrdinal(anchor)
		match := days >= 0
		switch v.Frequency {
		case "daily":
			match = match && days%int64(interval) == 0
		case "weekly":
			// Week boundaries are local Mondays, independent of DST-length days.
			anchorMonday := dateOrdinal(anchor) - int64((int(anchor.Weekday())+6)%7)
			week := (dateOrdinal(day) - int64((int(day.Weekday())+6)%7) - anchorMonday) / 7
			wanted := false
			for _, d := range v.Weekdays {
				wanted = wanted || d == int(day.Weekday())
			}
			match = match && week%int64(interval) == 0 && wanted
		case "monthly":
			months := (day.Year()-anchor.Year())*12 + int(day.Month()-anchor.Month())
			match = match && months%interval == 0 && day.Day() == v.Day
		default:
			return time.Time{}, errors.New("无法计算重复规则")
		}
		if match {
			if t := wallTime(day, v.Time, loc); !t.IsZero() && t.After(after) {
				return t.UTC(), nil
			}
		}
		day = day.AddDate(0, 0, 1)
	}
	return time.Time{}, fmt.Errorf("十年内没有匹配的重复日期")
}
