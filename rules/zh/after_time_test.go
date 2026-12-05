package zh_test

import (
	"testing"
	"time"

	"github.com/olebedev/when/rules"
	"github.com/olebedev/when/rules/zh"
)

func TestAfterTimeMonths(t *testing.T) {
	zone := time.FixedZone("UTC+8", 8*60*60)
	for _, tc := range []struct {
		text string
		base time.Time
		want time.Time
	}{
		{
			"一月后",
			time.Date(2024, time.January, 31, 14, 30, 0, 0, zone),
			time.Date(2024, time.February, 29, 14, 30, 0, 0, zone),
		},
		{
			"2月后",
			time.Date(2024, time.December, 31, 14, 30, 0, 0, zone),
			time.Date(2025, time.February, 28, 14, 30, 0, 0, zone),
		},
		{
			"3小时后",
			time.Date(2024, time.December, 31, 14, 30, 0, 0, zone),
			time.Date(2024, time.December, 31, 17, 30, 0, 0, zone),
		},
	} {
		t.Run(tc.text, func(t *testing.T) {
			match := zh.AfterTime(rules.Override).Find(tc.text)
			if match == nil {
				t.Fatal("relative time not matched")
			}
			var ctx rules.Context
			if ok, err := match.Apply(&ctx, &rules.Options{}, tc.base); err != nil || !ok {
				t.Fatalf("applying relative time returned %v, %v", ok, err)
			}
			got, err := ctx.Time(tc.base)
			if err != nil || got != tc.want {
				t.Fatalf("resolved time = %v, %v; want %v", got, err, tc.want)
			}
		})
	}
}
