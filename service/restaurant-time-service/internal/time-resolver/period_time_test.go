package timeresolver

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

var time7am = newOclockTime(7 * 3600)
var time6pm = newOclockTime(18 * 3600)

func TestCorrectPeriodTime(t *testing.T) {
	testTable := []struct {
		descriptor Printable
		text       string
	}{
		{newDayAllClosed(), "Closed"},
		{newDayAllOpen(), "Open all day"},
		{newSingleStartingTime(time7am), "Opens at 7 AM"},
		{newSingleClosingTime(time6pm), "Closes at 6 PM"},
		{newOpenClosePeriodTime(time7am, time6pm), "7 AM - 6 PM"},
		{newDayDescription(newOpenClosePeriodTime(time7am, time6pm), newOpenClosePeriodTime(time7am, time6pm)), "7 AM - 6 PM, 7 AM - 6 PM"},
		{newDayDescriptionTime(Monday, newOpenClosePeriodTime(time7am, time6pm)), "Monday: 7 AM - 6 PM"},
		{newDayDescriptionTime(Sunday, newSingleClosingTime(time6pm)), "Sunday: Closes at 6 PM"},
		{newDayDescriptionTime(Sunday, newDayAllClosed()), "Sunday: Closed"},
	}
	for _, tr := range testTable {
		t.Run("test "+tr.text, func(t *testing.T) {
			assert.Equal(t, tr.text, tr.descriptor.String(), "Wrong time output")
		})
	}
}
