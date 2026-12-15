package scanner

import (
	"regexp"
	"time"

	openapi_types "github.com/oapi-codegen/runtime/types"
)

// dateRe finds 2017-03-06, 2017.03.06 or 2017 03 06 set off by separators.
var dateRe = regexp.MustCompile(`(?:^|[\s._\-(\[])((?:19|20)\d{2})[\s._\-](0[1-9]|1[0-2])[\s._\-](0[1-9]|[12]\d|3[01])(?:$|[\s._\-)\]])`)

// episodeDate reads the air date from a date-coded episode name such as
// "Show - 2017-03-06 - Title" (ADR 0084). rest is the text after the date.
// A day the month does not have, such as 2017-02-30, is no date.
func episodeDate(name string) (date time.Time, rest string, ok bool) {
	m := dateRe.FindStringSubmatchIndex(name)
	if m == nil {
		return time.Time{}, "", false
	}
	y, mo, d := int(atoi32(name[m[2]:m[3]])), int(atoi32(name[m[4]:m[5]])), int(atoi32(name[m[6]:m[7]]))
	date = time.Date(y, time.Month(mo), d, 0, 0, 0, 0, time.UTC)
	if date.Day() != d {
		return time.Time{}, "", false
	}
	return date, name[m[1]:], true
}

// dateOf is the API form of an air date.
func dateOf(t *time.Time) *openapi_types.Date {
	if t == nil {
		return nil
	}
	return &openapi_types.Date{Time: *t}
}
