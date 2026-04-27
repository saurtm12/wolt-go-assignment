package timeresolver

type oclockTime struct {
	hours   uint
	minutes uint
	period  period
}

func (ot *oclockTime) String() string {
	return getFormattedHour(ot.hours, ot.minutes, ot.period)
}

func newOclockTime(seconds uint) *oclockTime {
	hours, minutes, period := get12ClockHourFromUnix(seconds)
	return &oclockTime{
		hours:   hours,
		minutes: minutes,
		period:  period,
	}
}

func newOclockTimeWithNextDayDescriptor(oclockTime Printable) Printable {
	return &compositeTime{
		descriptor: []Printable{oclockTime, fromString(nextDayDescriptor)},
		separator:  " ",
	}
}
