package timeresolver

import (
	"fmt"
	"sort"
	"strings"

	"wolt.com/restaurant/opening-hours/service/restaurant-time-service/api"
)

const nextDayDescriptor = "(next day)"
const secondsInOneDay = 24 * 60 * 60
const (
	AM period = "AM"
	PM period = "PM"
)

type WeekDay string

const (
	Monday WeekDay = "Monday"

	Tuesday WeekDay = "Tuesday"

	Wednesday WeekDay = "Wednesday"

	Thursday WeekDay = "Thursday"

	Friday WeekDay = "Friday"

	Saturday WeekDay = "Saturday"

	Sunday WeekDay = "Sunday"
)

var weekdaysFields = [7]WeekDay{Monday, Tuesday, Wednesday, Thursday, Friday, Saturday, Sunday}

// Monday = 1, Tuesday = 2, Wednesday = 3, Thursday = 4, Friday = 5, Saturday = 6, Sunday = 7
type WeekDayIndicator uint

type WeekEvent struct {
	Type api.EventType
	// Value UNIX time as how many seconds have been passed since midnight
	Value   int
	Weekday WeekDayIndicator
}

type OpenCloseTime struct {
	Open  WeekEvent
	Close WeekEvent
}

type period string

type Printable interface {
	String() string
}

type compositeTime struct {
	descriptor []Printable
	separator  string
}

func (ct *compositeTime) String() string {
	strs := make([]string, len(ct.descriptor))
	for i, t := range ct.descriptor {
		strs[i] = t.String()
	}
	return strings.Join(strs, ct.separator)
}

func InterpretOpeningHours(json api.RestaurantTimeOpeningRequest) (string, error) {
	openClosePairEvents, err := flattenWeekEventAndGroup(json)

	// initialize week time map
	weekOpenTime := make(map[WeekDay][]Printable)
	for _, weekDay := range weekdaysFields {
		weekOpenTime[weekDay] = []Printable{}
	}

	var openTime, closeTime WeekEvent
	for i := 0; i < len(openClosePairEvents); i++ {
		openTime, closeTime = openClosePairEvents[i].Open, openClosePairEvents[i].Close

		openTimeDescriptor := newOclockTime(uint(openTime.Value))
		closeTimeDescriptor := newOclockTime(uint(closeTime.Value))

		openDay, err := convertIndicatorWeekdayToStr(openTime.Weekday)
		if err != nil {
			return "", fmt.Errorf("error converting to week day %w", err)
		}
		if openTime.Weekday == closeTime.Weekday {
			// handle open time in a same day

			if openTime.Value < 30 && closeTime.Value >= secondsInOneDay-30 {
				// 1 edge case when openTime is 12AM at the beginning of the day, and end time is also 12 AM (after rounding) the next day
				weekOpenTime[openDay] = append(weekOpenTime[openDay], newOpenClosePeriodTime(openTimeDescriptor, newOclockTimeWithNextDayDescriptor(closeTimeDescriptor)))
			} else {
				weekOpenTime[openDay] = append(weekOpenTime[openDay], newOpenClosePeriodTime(openTimeDescriptor, closeTimeDescriptor))
			}
		} else if nextday, _ := getNextDay(openTime.Weekday); nextday == closeTime.Weekday && closeTimeDescriptor.period == AM {
			// span until next morning (not last over noon)
			if openTime.Value <= closeTime.Value {
				// i.e 10 AM - 11 AM (next day)
				// without this, it is confused
				weekOpenTime[openDay] = append(weekOpenTime[openDay], newOpenClosePeriodTime(openTimeDescriptor, newOclockTimeWithNextDayDescriptor(closeTimeDescriptor)))
			} else {
				// i.e 11 AM - 10 AM
				weekOpenTime[openDay] = append(weekOpenTime[openDay], newOpenClosePeriodTime(openTimeDescriptor, closeTimeDescriptor))
			}

		} else { // span more than one midnight and next noon
			err = handleOpenClosingTimeSpanMoreThanOneNightAndOneNoon(openTime, closeTime, weekOpenTime)
			if err != nil {
				return "", fmt.Errorf("error in handling open time span more than one day: %w", err)
			}
		}
	}

	weekDescriptors := []Printable{}
	for _, weekDay := range weekdaysFields {
		dayDescription := weekOpenTime[weekDay]
		if len(dayDescription) == 0 {
			// alternative: if we don't want to print weekdays when restaurant is closed, remove this.
			weekDescriptors = append(weekDescriptors, newDayDescriptionTime(weekDay, newDayAllClosed()))
		} else {
			weekDescriptors = append(weekDescriptors, newDayDescriptionTime(weekDay, dayDescription...))
		}
	}

	return multipleDayDescriptionTime(weekDescriptors).String(), err
}

// InterpreteOpeningHours is kept as a backward-compatible alias.
func InterpreteOpeningHours(json api.RestaurantTimeOpeningRequest) (string, error) {
	return InterpretOpeningHours(json)
}

func handleOpenClosingTimeSpanMoreThanOneNightAndOneNoon(openTime, closeTime WeekEvent, weekOpenTime map[WeekDay][]Printable) error {
	// duplicate function calls here but fine for encapsulating complicated logic
	openDay, err := convertIndicatorWeekdayToStr(openTime.Weekday)
	if err != nil {
		return fmt.Errorf("error converting to week day %w", err)
	}
	openTimeDescriptor := newOclockTime(uint(openTime.Value))
	closeTimeDescriptor := newOclockTime(uint(closeTime.Value))

	weekOpenTime[openDay] = append(weekOpenTime[openDay], newSingleStartingTime(openTimeDescriptor))
	for day, _ := getNextDay(openTime.Weekday); day != closeTime.Weekday; day, _ = getNextDay(day) {
		weekDay, err := convertIndicatorWeekdayToStr(day)
		if err != nil {
			return fmt.Errorf("error converting to week day %w", err)
		}
		weekOpenTime[weekDay] = append(weekOpenTime[weekDay], newDayAllOpen())
	}
	endDay, err := convertIndicatorWeekdayToStr(closeTime.Weekday)
	if err != nil {
		return fmt.Errorf("error converting to week day %w", err)
	}
	weekOpenTime[endDay] = append(weekOpenTime[endDay], newSingleClosingTime(closeTimeDescriptor))
	return err
}

func flattenWeekEventAndGroup(json api.RestaurantTimeOpeningRequest) ([]OpenCloseTime, error) {
	flattenEvents := []WeekEvent{}
	for _, day := range weekdaysFields {
		dayDescriptor, err := dayDescriptorForWeekday(json, day)
		if err != nil {
			return nil, err
		}
		dayOrd, err := convertStringWeekdayToInt(day)
		if err != nil {
			return nil, fmt.Errorf("can not convert %s to day order: %w", day, err)
		}

		err = validateCorrectUnixTime(dayDescriptor)
		if err != nil {
			return nil, fmt.Errorf("failed in validating input in %s: %w", day, err)
		}
		dayDescriptor, err = sortAndCheckNoDuplicatedTime(dayDescriptor)
		if err != nil {
			return nil, fmt.Errorf("failed interpreting %s with error: %w", day, err)
		}

		events := convertDayEventToWeekEvent(dayDescriptor, dayOrd)
		flattenEvents = append(flattenEvents, events...)
	}
	return reorderEventsAndCheckvalidityOfWeekEventsAndGroup(flattenEvents)
}

func dayDescriptorForWeekday(req api.RestaurantTimeOpeningRequest, day WeekDay) (api.DayDescriptor, error) {
	switch day {
	case Monday:
		return req.Monday, nil
	case Tuesday:
		return req.Tuesday, nil
	case Wednesday:
		return req.Wednesday, nil
	case Thursday:
		return req.Thursday, nil
	case Friday:
		return req.Friday, nil
	case Saturday:
		return req.Saturday, nil
	case Sunday:
		return req.Sunday, nil
	default:
		return nil, fmt.Errorf("unsupported week day: %s", day)
	}
}

func sortAndCheckNoDuplicatedTime(events api.DayDescriptor) (api.DayDescriptor, error) {
	sort.Slice(events, func(i, j int) bool {
		return events[i].Value < events[j].Value
	})
	for i := 1; i < len(events); i++ {
		if events[i].Value == events[i-1].Value {
			return nil, fmt.Errorf("duplicated event found with : %d", events[i].Value)
		}
	}
	return events, nil
}

// Special case when there is an opening time from last week that spans to the next week (basically span include the Sunday midnight)
// Claim: there is only 1 span that could last during this time and
// solution: to ensure the start-close are in pair, I would remove first element and put it at the end to make the continous working pair if there is the span
func reorderEventsAndCheckvalidityOfWeekEventsAndGroup(events []WeekEvent) ([]OpenCloseTime, error) {
	if len(events) == 0 {
		return []OpenCloseTime{}, nil
	}
	if len(events)%2 == 1 {
		return nil, fmt.Errorf("inconsistent event during the week")
	}

	if events[0].Type == api.Close {
		// reorder that put the first element to last
		events = append(events[1:], events[0])
	}
	// iterate in pair
	openClosePairs := make([]OpenCloseTime, len(events)/2)
	for i := 0; i < len(events)-1; i += 2 {
		if events[i].Type != api.Open || events[i+1].Type != api.Close {
			return nil, fmt.Errorf("event pair is not valid during the week")
		}
		openClosePairs[i/2] = OpenCloseTime{
			Open:  events[i],
			Close: events[i+1],
		}
	}
	return openClosePairs, nil
}
