package doctor

import (
	"errors"
	"net/url"
	"strconv"
)

// ruleSource names the vendor documentation a rule depends on (DR-18).
type ruleSource struct {
	URL string `json:"url"`
	// Checked is the date of the vendor documentation content the rule was last confirmed against, YYYY-MM-DD: the
	// day the live page was read, or a stored copy's date when only a copy could be read. It is never moved past the
	// content's own date.
	Checked string `json:"checked"`
}

func validateRuleSource(source *ruleSource) error {
	if source == nil {
		return errors.New("source is required")
	}
	return firstUnmet(
		require(isHTTPSURL(source.URL), "source.url %q is not an https URL with a host", source.URL),
		require(isCalendarDate(source.Checked), "source.checked %q is not a YYYY-MM-DD date", source.Checked),
	)
}

func isHTTPSURL(raw string) bool {
	parsed, err := url.Parse(raw)
	return err == nil && parsed.Scheme == "https" && parsed.Host != ""
}

// isCalendarDate accepts a YYYY-MM-DD date that exists. It parses by hand because the library does not import time
// (DR-1).
func isCalendarDate(date string) bool {
	shaped := len(date) == len("2006-01-02") && date[4] == '-' && date[7] == '-' &&
		isDecimal(date[0:4]) && isDecimal(date[5:7]) && isDecimal(date[8:10])
	if !shaped {
		return false
	}
	year, _ := strconv.Atoi(date[0:4])
	month, _ := strconv.Atoi(date[5:7])
	day, _ := strconv.Atoi(date[8:10])
	return month >= 1 && month <= 12 && day >= 1 && day <= daysInMonth(year, month)
}

func daysInMonth(year, month int) int {
	switch month {
	case 2:
		if year%4 == 0 && (year%100 != 0 || year%400 == 0) {
			return 29
		}
		return 28
	case 4, 6, 9, 11:
		return 30
	}
	return 31
}
