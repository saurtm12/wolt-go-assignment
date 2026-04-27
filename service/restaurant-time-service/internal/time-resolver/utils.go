package timeresolver

import (
	"fmt"

	"wolt.com/restaurant/opening-hours/service/restaurant-time-service/api"
)

// expect 0 <= secondSinceMidnight < 86400
func get12ClockHourFromUnix(secondSinceMidnight uint) (uint, uint, period) {
	totalMinutes := (secondSinceMidnight + 30) / 60 // add 30 seconds to round to the nearest minutes
	hours := totalMinutes / 60
	minutes := totalMinutes % 60
	period := AM
	if hours >= 12 && hours < 24 {
		period = PM
		if hours > 12 {
			hours = hours - 12
		}
	}
	if hours == 0 || hours == 24 {
		hours = 12
	}
	return uint(hours), uint(minutes), period
}

func getFormattedHour(hours, minutes uint, period period) string {
	if minutes != 0 {
		return fmt.Sprintf("%v:%02d %s", hours, minutes, period)
	} else {
		return fmt.Sprintf("%v %s", hours, period)
	}
}

func convertStringWeekdayToInt(d WeekDay) (WeekDayIndicator, error) {
	for i, weekday := range weekdaysFields {
		if weekday == d {
			return WeekDayIndicator(i + 1), nil
		}
	}
	return 0, fmt.Errorf("not a valid weekday: %s", d)
}

func convertIndicatorWeekdayToStr(i WeekDayIndicator) (WeekDay, error) {
	if i <= 0 || i > 7 {
		return "", fmt.Errorf("invalid week day indicator: %d", i)
	}
	return weekdaysFields[i-1], nil
}

func getNextDay(d WeekDayIndicator) (WeekDayIndicator, error) {
	if d < 1 || d > 7 {
		return 0, fmt.Errorf("not a valid weekday: %d", d)
	}
	return (d % 7) + 1, nil
}

func validateCorrectUnixTime(events api.DayDescriptor) error {
	for i := 0; i < len(events); i++ {
		if events[i].Value < 0 || events[i].Value >= secondsInOneDay {
			return fmt.Errorf("invalid UNIX value : %d", events[i].Value)
		}
	}
	return nil
}

type simplePrintable struct {
	value string
}

func (sp *simplePrintable) String() string {
	return sp.value
}

func fromString(str string) Printable {
	return &simplePrintable{str}
}

func convertDayEventToWeekEvent(dayEvents api.DayDescriptor, indicator WeekDayIndicator) []WeekEvent {
	weekEvents := make([]WeekEvent, len(dayEvents))
	for i, event := range dayEvents {
		weekEvents[i] = WeekEvent{
			Type:    event.Type,
			Value:   event.Value,
			Weekday: indicator,
		}
	}
	return weekEvents
}
