package timeresolver

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGet12ClockHourFromUnix(t *testing.T) {
	testTable := []struct {
		seconds uint
		text    string
	}{
		{0, "12 AM"},
		{3600, "1 AM"},
		{86399, "12 AM"},
		{43200, "12 PM"},
		{43140, "11:59 AM"},
		{43260, "12:01 PM"},
		{64800, "6 PM"},
		{45000, "12:30 PM"},
	}
	for _, tr := range testTable {
		t.Run("test "+tr.text, func(t *testing.T) {
			time := newOclockTime(tr.seconds)
			assert.Equal(t, tr.text, time.String(), "Wrong time output")
		})
	}
}
