package timeresolver

func newSingleStartingTime(openingTime Printable) Printable {
	descriptor := []Printable{
		fromString("Opens at"),
		openingTime,
	}
	return &compositeTime{
		descriptor: descriptor,
		separator:  " ",
	}
}

func newSingleClosingTime(openingTime Printable) Printable {
	descriptor := []Printable{
		fromString("Closes at"),
		openingTime,
	}
	return &compositeTime{
		descriptor: descriptor,
		separator:  " ",
	}
}

func newOpenClosePeriodTime(openingTime Printable, closingTime Printable) Printable {
	return &compositeTime{
		descriptor: []Printable{openingTime, closingTime},
		separator:  " - ",
	}
}

func newDayDescription(times ...Printable) Printable {
	return &compositeTime{
		descriptor: times,
		separator:  ", ",
	}
}

func newDayDescriptionTime(dayofweek WeekDay, multiplePeriods ...Printable) Printable {
	return &compositeTime{
		descriptor: append([]Printable{
			fromString(string(dayofweek))},
			newDayDescription(multiplePeriods...),
		),
		separator: ": ",
	}
}

func newDayAllClosed() Printable {
	return &simplePrintable{"Closed"}
}

func newDayAllOpen() Printable {
	return &simplePrintable{"Open all day"}
}

func multipleDayDescriptionTime(days []Printable) Printable {
	return &compositeTime{
		descriptor: days,
		separator:  "\n",
	}
}
