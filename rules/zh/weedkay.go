package zh

import (
	"regexp"
	"strings"
	"time"

	"github.com/olebedev/when/rules"
)

func Weekday(s rules.Strategy) rules.Rule {
	overwrite := s == rules.Override

	return &rules.F{
		RegExp: regexp.MustCompile("(?i)" +
			"(?:(本|这|下|上|这个|下个|上个|下下)\\s*)?" +
			"(?:(周|礼拜|星期)\\s*)" +
			"(1|2|3|4|5|6|天|一|二|三|四|五|六|日)" +
			"(?:\\W|$)",
		),

		Applier: func(m *rules.Match, c *rules.Context, o *rules.Options, ref time.Time) (bool, error) {
			_ = overwrite

			if strings.TrimSpace(m.Captures[1]) == "" {
				return false, nil
			}

			day := strings.ToLower(strings.TrimSpace(m.Captures[2]))
			norm := strings.ToLower(strings.TrimSpace(m.Captures[0]))
			dayInt, ok := WEEKDAY_OFFSET[day]
			if !ok {
				return false, nil
			}

			if c.Duration != 0 && !overwrite {
				return false, nil
			}

			// WEEKDAY_OFFSET numbers the week from Monday (1) to Sunday (7).
			refDay := int(ref.Weekday())
			if refDay == int(time.Sunday) {
				refDay = 7
			}

			days := dayInt - refDay
			switch {
			case strings.Contains(norm, "上"):
				days -= 7
			case strings.Contains(norm, "下下"):
				days += 14
			case strings.Contains(norm, "下"):
				days += 7
			}
			if days != 0 {
				c.Duration = time.Duration(days) * 24 * time.Hour
			}

			return true, nil
		},
	}
}
