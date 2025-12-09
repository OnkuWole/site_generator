package utils

import (
	"time"
)

// FormatDate formats a time.Time to a human-readable string
func FormatDate(t time.Time) string {
	return t.Format("January 2, 2006")
}

// FormatDateTime formats a time.Time with date and time
func FormatDateTime(t time.Time) string {
	return t.Format("January 2, 2006 at 3:04 PM")
}

// FormatISO formats a time.Time to ISO 8601 format
func FormatISO(t time.Time) string {
	return t.Format(time.RFC3339)
}

// ParseDate parses a date string in common formats
func ParseDate(s string) (time.Time, error) {
	formats := []string{
		time.RFC3339,
		"2006-01-02",
		"2006/01/02",
		"January 2, 2006",
		"Jan 2, 2006",
		"2006-01-02 15:04:05",
	}

	var lastErr error
	for _, format := range formats {
		t, err := time.Parse(format, s)
		if err == nil {
			return t, nil
		}
		lastErr = err
	}

	return time.Time{}, lastErr
}

// TimeAgo returns a human-readable string representing how long ago a time was
func TimeAgo(t time.Time) string {
	now := time.Now()
	diff := now.Sub(t)

	switch {
	case diff < time.Minute:
		return "just now"
	case diff < time.Hour:
		minutes := int(diff.Minutes())
		if minutes == 1 {
			return "1 minute ago"
		}
		return formatTimeAgo(minutes, "minute")
	case diff < 24*time.Hour:
		hours := int(diff.Hours())
		if hours == 1 {
			return "1 hour ago"
		}
		return formatTimeAgo(hours, "hour")
	case diff < 30*24*time.Hour:
		days := int(diff.Hours() / 24)
		if days == 1 {
			return "1 day ago"
		}
		return formatTimeAgo(days, "day")
	case diff < 365*24*time.Hour:
		months := int(diff.Hours() / 24 / 30)
		if months == 1 {
			return "1 month ago"
		}
		return formatTimeAgo(months, "month")
	default:
		years := int(diff.Hours() / 24 / 365)
		if years == 1 {
			return "1 year ago"
		}
		return formatTimeAgo(years, "year")
	}
}

func formatTimeAgo(value int, unit string) string {
	return time.Duration(value).String() + " " + unit + "s ago"
}

// IsToday checks if a time is today
func IsToday(t time.Time) bool {
	now := time.Now()
	y1, m1, d1 := t.Date()
	y2, m2, d2 := now.Date()
	return y1 == y2 && m1 == m2 && d1 == d2
}

// IsYesterday checks if a time is yesterday
func IsYesterday(t time.Time) bool {
	yesterday := time.Now().AddDate(0, 0, -1)
	y1, m1, d1 := t.Date()
	y2, m2, d2 := yesterday.Date()
	return y1 == y2 && m1 == m2 && d1 == d2
}

// IsFuture checks if a time is in the future
func IsFuture(t time.Time) bool {
	return t.After(time.Now())
}

// IsPast checks if a time is in the past
func IsPast(t time.Time) bool {
	return t.Before(time.Now())
}

// StartOfDay returns the start of the day for a given time
func StartOfDay(t time.Time) time.Time {
	year, month, day := t.Date()
	return time.Date(year, month, day, 0, 0, 0, 0, t.Location())
}

// EndOfDay returns the end of the day for a given time
func EndOfDay(t time.Time) time.Time {
	year, month, day := t.Date()
	return time.Date(year, month, day, 23, 59, 59, 999999999, t.Location())
}

// DaysBetween returns the number of days between two times
func DaysBetween(t1, t2 time.Time) int {
	diff := t2.Sub(t1)
	return int(diff.Hours() / 24)
}

