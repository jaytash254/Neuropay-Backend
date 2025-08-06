package utils

import (
	"time"
)

// EAT represents East Africa Time timezone
var EAT *time.Location

func init() {
	// Load East Africa Time timezone
	var err error
	EAT, err = time.LoadLocation("Africa/Nairobi")
	if err != nil {
		// Fallback to UTC+3 if loading fails
		EAT = time.FixedZone("EAT", 3*60*60)
	}
}

// NowEAT returns the current time in East Africa Time
func NowEAT() time.Time {
	return time.Now().In(EAT)
}

// ToEAT converts a time to East Africa Time
func ToEAT(t time.Time) time.Time {
	return t.In(EAT)
}

// FormatEAT formats a time in EAT with a standard format
func FormatEAT(t time.Time) string {
	return t.In(EAT).Format("2006-01-02 15:04:05 MST")
}

// FormatEATShort formats a time in EAT with short format
func FormatEATShort(t time.Time) string {
	return t.In(EAT).Format("2006-01-02 15:04:05")
}

// ParseEAT parses a time string and returns it in EAT
func ParseEAT(layout, value string) (time.Time, error) {
	t, err := time.Parse(layout, value)
	if err != nil {
		return time.Time{}, err
	}
	return t.In(EAT), nil
}

// StartOfDayEAT returns the start of the day (00:00:00) in EAT for the given time
func StartOfDayEAT(t time.Time) time.Time {
	tEAT := t.In(EAT)
	return time.Date(tEAT.Year(), tEAT.Month(), tEAT.Day(), 0, 0, 0, 0, EAT)
}

// EndOfDayEAT returns the end of the day (23:59:59) in EAT for the given time
func EndOfDayEAT(t time.Time) time.Time {
	tEAT := t.In(EAT)
	return time.Date(tEAT.Year(), tEAT.Month(), tEAT.Day(), 23, 59, 59, 999999999, EAT)
}

// TodayEAT returns today's date range in EAT (start and end of day)
func TodayEAT() (time.Time, time.Time) {
	now := NowEAT()
	start := StartOfDayEAT(now)
	end := EndOfDayEAT(now)
	return start, end
}
