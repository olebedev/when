package en_test

import (
	"testing"
	"time"

	"github.com/olebedev/when"
	"github.com/olebedev/when/rules"
	"github.com/olebedev/when/rules/en"
	"github.com/stretchr/testify/require"
)

func TestWeekday(t *testing.T) {
	// current is Friday
	fixt := []Fixture{
		// past/last
		{"do it for the past Monday", 14, "past Monday", -(2 * 24 * time.Hour)},
		{"past saturday", 0, "past saturday", -(4 * 24 * time.Hour)},
		{"past friday", 0, "past friday", -(5 * 24 * time.Hour)},
		{"past wednesday", 0, "past wednesday", -(7 * 24 * time.Hour)},
		{"past tuesday", 0, "past tuesday", -(24 * time.Hour)},
		// next
		{"next tuesday", 0, "next tuesday", 6 * 24 * time.Hour},
		{"drop me a line at next wednesday", 18, "next wednesday", 7 * 24 * time.Hour},
		{"next saturday", 0, "next saturday", 3 * 24 * time.Hour},
		// this
		{"this tuesday", 0, "this tuesday", -(24 * time.Hour)},
		{"drop me a line at this wednesday", 18, "this wednesday", 0},
		{"this saturday", 0, "this saturday", 3 * 24 * time.Hour},
	}

	w := when.New(nil)

	w.Add(en.Weekday(rules.Override))

	ApplyFixtures(t, "en.Weekday", w, fixt)
}

func TestWeekdayAcrossDaylightSaving(t *testing.T) {
	location, err := time.LoadLocation("America/New_York")
	require.NoError(t, err)

	w := when.New(nil)
	w.Add(en.All...)

	springReference := time.Date(2026, time.March, 7, 23, 30, 0, 0, location)
	fallReference := time.Date(2026, time.November, 1, 23, 30, 0, 0, location)
	fallSaturday := time.Date(2026, time.October, 31, 23, 30, 0, 0, location)

	for _, test := range []struct {
		text      string
		reference time.Time
		want      time.Time
		duration  time.Duration
	}{
		{"next sunday", springReference, time.Date(2026, time.March, 8, 23, 30, 0, 0, location), 23 * time.Hour},
		{"next sunday at 14:00", springReference, time.Date(2026, time.March, 8, 14, 0, 0, 0, location), 23 * time.Hour},
		{"last saturday", fallReference, fallSaturday, -25 * time.Hour},
	} {
		t.Run(test.text, func(t *testing.T) {
			result, err := w.Parse(test.text, test.reference)
			require.NoError(t, err)
			require.NotNil(t, result)
			require.Equal(t, test.want, result.Time)
			require.Equal(t, test.duration, result.Duration)
		})
	}
}
