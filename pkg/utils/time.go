package utils

import (
	"fmt"
	"time"
)

func GetCurrTimeStamp() time.Time {
	return time.Now().UTC()
}

func GetEndOfTheDayTimestamp(startTime time.Time) time.Time {
	return time.Date(
		startTime.Year(),
		startTime.Month(),
		startTime.Day(),
		23,
		59,
		59,
		0,
		startTime.Location(),
	)
}

/*
Note:

	Set the end time to the end of the current week (assuming Sunday as the last day of the week).
	daysUntilEndOfWeek - 6 represents Saturday as `time.Weekday` treats Sunday as 0
*/
func GetEndOfTheWeekTimestamp(startTime time.Time) time.Time {
	daysUntilEndOfWeek := 6 - startTime.Weekday()
	endTime := startTime.AddDate(0, 0, int(daysUntilEndOfWeek)).
		Truncate(24 * time.Hour).
		Add(24*time.Hour - time.Nanosecond)

	return endTime
}

func GetEndOfTheMonthTimestamp(startTime time.Time) time.Time {
	return time.Date(
		startTime.Year(),
		startTime.Month()+1,
		0,
		23,
		59,
		59,
		0,
		startTime.Location(),
	)
}

func FormatDuration(duration time.Duration) string {
	days := duration / (24 * time.Hour)
	hours := (duration % (24 * time.Hour)) / time.Hour
	minutes := (duration % time.Hour) / time.Minute
	seconds := (duration % time.Minute) / time.Second
	return fmt.Sprintf("%dd %dh %dm %ds", days, hours, minutes, seconds)
}
