//go:build integration_tests || unit_tests || domain_tests || domain_unit_tests

package domain

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	// The time zone database is embedded in the test binary, so that the
	// daylight saving tests do not depend on the zoneinfo of the container.
	_ "time/tzdata"
)

// values returns the values of a set, lowest first.
//
// This function was written by an AI agent (Claude).
func values(set valueSet) []int {
	var list []int
	for value := range 64 {
		if set.has(value) {
			list = append(list, value)
		}
	}
	return list
}

// valueRange returns the values from first to last.
//
// This function was written by an AI agent (Claude).
func valueRange(first, last int) []int {
	var list []int
	for value := first; value <= last; value++ {
		list = append(list, value)
	}
	return list
}

// mustParse parses a schedule and fails the test when it is not valid.
//
// This function was written by an AI agent (Claude).
func mustParse(t *testing.T, weekday, hour, minute string) ParsedSchedule {
	t.Helper()
	parsed, err := Schedule{Weekday: weekday, Hour: hour, Minute: minute}.Parse()
	if err != nil {
		t.Fatalf("parsing %q %q %q: %v", weekday, hour, minute, err)
	}
	return parsed
}

// madrid loads the time zone of Madrid, whose daylight saving changes of
// 2026 happen at 01:00 UTC on 29 March (02:00 CET jumps to 03:00 CEST) and
// on 25 October (03:00 CEST goes back to 02:00 CET).
//
// This function was written by an AI agent (Claude).
func madrid(t *testing.T) *time.Location {
	t.Helper()
	loc, err := time.LoadLocation("Europe/Madrid")
	if err != nil {
		t.Fatalf("loading Europe/Madrid: %v", err)
	}
	return loc
}

// utc returns the instant of the given date and time in UTC.
//
// This function was written by an AI agent (Claude).
func utc(year int, month time.Month, dayOfMonth, hour, minute, second int) time.Time {
	return time.Date(year, month, dayOfMonth, hour, minute, second, 0, time.UTC)
}

// TestScheduleParse checks the sets of values that each syntax of decision
// 0003 matches: any value, numbers, ranges, steps over any value and over a
// range, lists, Sunday written as 7, leading zeros and steps larger than the
// field.
//
// This test was written by an AI agent (Claude).
func TestScheduleParse(t *testing.T) {
	cases := []struct {
		name                     string
		weekday, hour, minute    string
		weekdays, hours, minutes []int
	}{
		{"any value", "*", "*", "*", valueRange(0, 6), valueRange(0, 23), valueRange(0, 59)},
		{"examples of the decision", "1-5,0", "8,12,18", "10", valueRange(0, 5), []int{8, 12, 18}, []int{10}},
		{"Sunday as 7", "7", "0", "0", []int{0}, []int{0}, []int{0}},
		{"Sunday as 0 and 7", "0,7", "23", "59", []int{0}, []int{23}, []int{59}},
		{"range up to 7", "5-7", "*/6", "0-30/10", []int{0, 5, 6}, []int{0, 6, 12, 18}, []int{0, 10, 20, 30}},
		{"step over any weekday", "*/2", "1-1", "*/15", []int{0, 2, 4, 6}, []int{1}, []int{0, 15, 30, 45}},
		{"step larger than the field", "1", "*/100", "10-20/99999999999", []int{1}, []int{0}, []int{10}},
		{"leading zeros", "05", "08", "007", []int{5}, []int{8}, []int{7}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			parsed := mustParse(t, c.weekday, c.hour, c.minute)
			if got := values(parsed.weekdays); !slices.Equal(got, c.weekdays) {
				t.Errorf("weekdays: got %v, want %v", got, c.weekdays)
			}
			if got := values(parsed.hours); !slices.Equal(got, c.hours) {
				t.Errorf("hours: got %v, want %v", got, c.hours)
			}
			if got := values(parsed.minutes); !slices.Equal(got, c.minutes) {
				t.Errorf("minutes: got %v, want %v", got, c.minutes)
			}
		})
	}
}

// TestScheduleParseErrors checks every error of decision 0003: a missing
// field, a value out of range, a range whose start is greater than its end,
// a step of 0 and any value that does not follow the syntax; and that every
// error of every field is reported (REQ-014).
//
// This test was written by an AI agent (Claude).
func TestScheduleParseErrors(t *testing.T) {
	cases := []struct {
		name     string
		schedule Schedule
		want     []InvalidScheduleError
	}{
		{"missing weekday", Schedule{Hour: "1", Minute: "2"}, []InvalidScheduleError{{ScheduleWeekday, "", reasonMissing}}},
		{"missing minute", Schedule{Weekday: "1", Hour: "2"}, []InvalidScheduleError{{ScheduleMinute, "", reasonMissing}}},
		{"weekday out of range", Schedule{"8", "1", "1"}, []InvalidScheduleError{{ScheduleWeekday, "8", reasonOutOfRange}}},
		{"hour out of range", Schedule{"1", "24", "1"}, []InvalidScheduleError{{ScheduleHour, "24", reasonOutOfRange}}},
		{"minute out of range in a range", Schedule{"1", "1", "50-60"}, []InvalidScheduleError{{ScheduleMinute, "50-60", reasonOutOfRange}}},
		{"start of range out of range", Schedule{"1", "25-26", "1"}, []InvalidScheduleError{{ScheduleHour, "25-26", reasonOutOfRange}}},
		{"number too large", Schedule{"1", "1", "99999999999999999999"}, []InvalidScheduleError{{ScheduleMinute, "99999999999999999999", reasonOutOfRange}}},
		{"step too large", Schedule{"1", "*/99999999999999999999", "1"}, []InvalidScheduleError{{ScheduleHour, "*/99999999999999999999", reasonOutOfRange}}},
		{"inverse range", Schedule{"5-1", "1", "1"}, []InvalidScheduleError{{ScheduleWeekday, "5-1", reasonInverseRange}}},
		{"zero step", Schedule{"1", "1", "*/0"}, []InvalidScheduleError{{ScheduleMinute, "*/0", reasonZeroStep}}},
		{"weekday name", Schedule{"mon", "1", "1"}, []InvalidScheduleError{{ScheduleWeekday, "mon", reasonSyntax}}},
		{"step over a number", Schedule{"1", "1", "5/10"}, []InvalidScheduleError{{ScheduleMinute, "5/10", reasonSyntax}}},
		{"empty element", Schedule{"1", "1,,2", "1"}, []InvalidScheduleError{{ScheduleHour, "", reasonSyntax}}},
		{"negative number", Schedule{"1", "-1", "1"}, []InvalidScheduleError{{ScheduleHour, "-1", reasonSyntax}}},
		{"range without end", Schedule{"1-", "1", "1"}, []InvalidScheduleError{{ScheduleWeekday, "1-", reasonSyntax}}},
		{"step without value", Schedule{"1", "1", "*/"}, []InvalidScheduleError{{ScheduleMinute, "*/", reasonSyntax}}},
		{"spaces", Schedule{"1", " 1", "1"}, []InvalidScheduleError{{ScheduleHour, " 1", reasonSyntax}}},
		{"plus sign", Schedule{"1", "+1", "1"}, []InvalidScheduleError{{ScheduleHour, "+1", reasonSyntax}}},
		{"double range", Schedule{"1-2-3", "1", "1"}, []InvalidScheduleError{{ScheduleWeekday, "1-2-3", reasonSyntax}}},
		{"range from any value", Schedule{"*-5", "1", "1"}, []InvalidScheduleError{{ScheduleWeekday, "*-5", reasonSyntax}}},
		{"double step", Schedule{"1", "1", "1-2/2/3"}, []InvalidScheduleError{{ScheduleMinute, "1-2/2/3", reasonSyntax}}},
		{"every error of every field", Schedule{"8", "abc,24,3", "*/0"}, []InvalidScheduleError{
			{ScheduleWeekday, "8", reasonOutOfRange},
			{ScheduleHour, "abc", reasonSyntax},
			{ScheduleHour, "24", reasonOutOfRange},
			{ScheduleMinute, "*/0", reasonZeroStep},
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			parsed, err := c.schedule.Parse()
			if err == nil {
				t.Fatalf("got no error, want %v", c.want)
			}
			if parsed != (ParsedSchedule{}) {
				t.Errorf("got a parsed schedule %+v with an error", parsed)
			}
			joined, ok := err.(interface{ Unwrap() []error })
			if !ok {
				t.Fatalf("the error %v does not join the errors of each field", err)
			}
			var got []InvalidScheduleError
			for _, single := range joined.Unwrap() {
				var invalid *InvalidScheduleError
				if !errors.As(single, &invalid) {
					t.Fatalf("error %v is not an *InvalidScheduleError", single)
				}
				got = append(got, *invalid)
			}
			if !slices.Equal(got, c.want) {
				t.Fatalf("got %+v, want %+v", got, c.want)
			}
		})
	}
}

// TestInvalidScheduleErrorMessage checks the message of a schedule error.
//
// This test was written by an AI agent (Claude).
func TestInvalidScheduleErrorMessage(t *testing.T) {
	err := &InvalidScheduleError{Field: ScheduleHour, Value: "24", Reason: reasonOutOfRange}
	if got, want := err.Error(), `invalid hour "24": a value is out of range`; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

// TestScheduleNext checks the next occurrence of a schedule in UTC: later the
// same day, the next matching day, over a weekend, strictly after an
// occurrence, within the same minute, Sunday written as 7 and every minute.
//
// This test was written by an AI agent (Claude).
func TestScheduleNext(t *testing.T) {
	workdays := mustParse(t, "1-5", "8,12,18", "10")
	cases := []struct {
		name     string
		schedule ParsedSchedule
		after    time.Time
		want     time.Time
	}{
		{"later the same day", workdays, utc(2026, 11, 27, 9, 0, 0), utc(2026, 11, 27, 12, 10, 0)},
		{"over the weekend", workdays, utc(2026, 11, 27, 18, 10, 0), utc(2026, 11, 30, 8, 10, 0)},
		{"from a Saturday", workdays, utc(2026, 11, 28, 12, 0, 0), utc(2026, 11, 30, 8, 10, 0)},
		{"strictly after an occurrence", workdays, utc(2026, 11, 27, 12, 10, 0), utc(2026, 11, 27, 18, 10, 0)},
		{"within the minute of an occurrence", workdays, utc(2026, 11, 27, 12, 10, 4), utc(2026, 11, 27, 18, 10, 0)},
		{"just before an occurrence", workdays, utc(2026, 11, 27, 12, 9, 59), utc(2026, 11, 27, 12, 10, 0)},
		{"later hour, earlier minute", mustParse(t, "*", "8,9", "30"), utc(2026, 11, 27, 8, 45, 0), utc(2026, 11, 27, 9, 30, 0)},
		{"Sunday as 7", mustParse(t, "7", "5", "30"), utc(2026, 11, 27, 9, 0, 0), utc(2026, 11, 29, 5, 30, 0)},
		{"a week later", mustParse(t, "5", "9", "0"), utc(2026, 11, 27, 9, 0, 0), utc(2026, 12, 4, 9, 0, 0)},
		{"every minute", mustParse(t, "*", "*", "*"), utc(2026, 11, 27, 23, 59, 30), utc(2026, 11, 28, 0, 0, 0)},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, ok := c.schedule.Next(c.after, time.UTC)
			if !ok || !got.Equal(c.want) {
				t.Fatalf("got %v %v, want %v", got, ok, c.want)
			}
		})
	}
}

// TestScheduleNextInLocalTime checks that a schedule is read in the time zone
// given and its occurrence returned as an instant.
//
// This test was written by an AI agent (Claude).
func TestScheduleNextInLocalTime(t *testing.T) {
	loc := madrid(t)
	got, ok := mustParse(t, "*", "7", "10").Next(utc(2026, 11, 27, 7, 0, 0), loc)
	// 07:10 in Madrid in winter, UTC+1, is 06:10 UTC of the next day.
	if want := utc(2026, 11, 28, 6, 10, 0); !ok || !got.Equal(want) {
		t.Fatalf("got %v %v, want %v", got, ok, want)
	}
}

// TestScheduleDaylightSaving checks the rule of cron for daylight saving
// changes (decision 0003): a skipped wall clock time runs right after the
// change, several skipped times run once at that instant, and a repeated
// wall clock time runs only at its first occurrence.
//
// This test was written by an AI agent (Claude).
func TestScheduleDaylightSaving(t *testing.T) {
	loc := madrid(t)
	at0230 := mustParse(t, "*", "2", "30")
	every15 := mustParse(t, "*", "*", "*/15")
	cases := []struct {
		name     string
		schedule ParsedSchedule
		after    time.Time
		want     time.Time
	}{
		// 29 March: 02:00 CET (01:00 UTC) jumps to 03:00 CEST.
		{"skipped time runs at the change", at0230, utc(2026, 3, 29, 0, 0, 0), utc(2026, 3, 29, 1, 0, 0)},
		{"skipped time runs once", at0230, utc(2026, 3, 29, 1, 0, 0), utc(2026, 3, 30, 0, 30, 0)},
		{"skipped times run at the change", every15, utc(2026, 3, 29, 0, 50, 0), utc(2026, 3, 29, 1, 0, 0)},
		{"after the skipped times", every15, utc(2026, 3, 29, 1, 0, 0), utc(2026, 3, 29, 1, 15, 0)},
		// 25 October: 03:00 CEST (01:00 UTC) goes back to 02:00 CET.
		{"repeated time runs at its first occurrence", at0230, utc(2026, 10, 24, 22, 0, 0), utc(2026, 10, 25, 0, 30, 0)},
		{"repeated time does not run again", at0230, utc(2026, 10, 25, 0, 30, 0), utc(2026, 10, 26, 1, 30, 0)},
		{"second pass of the repeated hour is passed over", every15, utc(2026, 10, 25, 0, 50, 0), utc(2026, 10, 25, 2, 0, 0)},
		{"from within the second pass", every15, utc(2026, 10, 25, 1, 20, 0), utc(2026, 10, 25, 2, 0, 0)},
		{"day of a change, outside the change", mustParse(t, "*", "12", "0"), utc(2026, 10, 25, 0, 0, 0), utc(2026, 10, 25, 11, 0, 0)},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, ok := c.schedule.Next(c.after, loc)
			if !ok || !got.Equal(c.want) {
				t.Fatalf("got %v %v, want %v", got, ok, c.want)
			}
		})
	}
}

// TestScheduleWithoutOccurrences checks that the zero value of a parsed
// schedule, which no valid schedule gives, has no occurrence.
//
// This test was written by an AI agent (Claude).
func TestScheduleWithoutOccurrences(t *testing.T) {
	var empty ParsedSchedule
	if next, ok := empty.Next(utc(2026, 11, 27, 0, 0, 0), time.UTC); ok {
		t.Fatalf("got occurrence %v", next)
	}
	if empty.HasOccurrence(utc(2026, 11, 1, 0, 0, 0), utc(2026, 12, 1, 0, 0, 0), time.UTC) {
		t.Fatal("got an occurrence")
	}
}

// TestScheduleHasOccurrence checks the bounds of the interval: an occurrence
// at its end counts, an occurrence at its start does not.
//
// This test was written by an AI agent (Claude).
func TestScheduleHasOccurrence(t *testing.T) {
	daily := mustParse(t, "*", "12", "0")
	cases := []struct {
		name     string
		from, to time.Time
		want     bool
	}{
		{"occurrence inside", utc(2026, 11, 27, 11, 0, 0), utc(2026, 11, 27, 12, 30, 0), true},
		{"occurrence at the end", utc(2026, 11, 27, 11, 0, 0), utc(2026, 11, 27, 12, 0, 0), true},
		{"occurrence at the start", utc(2026, 11, 27, 12, 0, 0), utc(2026, 11, 28, 11, 59, 59), false},
		{"no occurrence", utc(2026, 11, 27, 12, 30, 0), utc(2026, 11, 27, 23, 0, 0), false},
		{"end before start", utc(2026, 11, 27, 13, 0, 0), utc(2026, 11, 27, 11, 0, 0), false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := daily.HasOccurrence(c.from, c.to, time.UTC); got != c.want {
				t.Fatalf("got %v, want %v", got, c.want)
			}
		})
	}
}

// TestScheduledActionDue checks when a scheduled action is due (REQ-088,
// decision 0007), with the example of the requirement: mirrors updated at
// 12:00, last successful update at 11:00, now 12:30.
//
// This test was written by an AI agent (Claude).
func TestScheduledActionDue(t *testing.T) {
	daily := mustParse(t, "*", "12", "0")
	cases := []struct {
		name                   string
		firstSeen, lastSuccess time.Time
		now                    time.Time
		want                   bool
	}{
		{"example of the requirement", utc(2026, 11, 1, 0, 0, 0), utc(2026, 11, 27, 11, 0, 0), utc(2026, 11, 27, 12, 30, 0), true},
		{"before the occurrence", utc(2026, 11, 1, 0, 0, 0), utc(2026, 11, 27, 11, 0, 0), utc(2026, 11, 27, 11, 59, 0), false},
		{"already done", utc(2026, 11, 1, 0, 0, 0), utc(2026, 11, 27, 12, 0, 4), utc(2026, 11, 27, 18, 0, 0), false},
		{"several occurrences missed", utc(2026, 11, 1, 0, 0, 0), utc(2026, 11, 20, 12, 0, 4), utc(2026, 11, 27, 18, 0, 0), true},
		{"never succeeded, first occurrence not reached", utc(2026, 11, 27, 12, 5, 0), time.Time{}, utc(2026, 11, 27, 12, 30, 0), false},
		{"never succeeded, first occurrence reached", utc(2026, 11, 27, 11, 0, 0), time.Time{}, utc(2026, 11, 27, 12, 30, 0), true},
		{"just found", utc(2026, 11, 27, 12, 30, 0), time.Time{}, utc(2026, 11, 27, 12, 30, 0), false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			action := ScheduledAction{Schedule: daily, FirstSeen: c.firstSeen, LastSuccess: c.lastSuccess}
			if got := action.Due(c.now, time.UTC); got != c.want {
				t.Fatalf("got %v, want %v", got, c.want)
			}
		})
	}
}

// TestDueActions checks that only the due actions are returned, once each
// and in the order given, and the span of the operation with its counts.
//
// This test was written by an AI agent (Claude).
func TestDueActions(t *testing.T) {
	recorder := recordSpans(t)
	daily := mustParse(t, "*", "12", "0")
	now := utc(2026, 11, 27, 12, 30, 0)
	week := utc(2026, 11, 20, 0, 0, 0)
	actions := []ScheduledAction{
		{Resource: ResourceRef{Kind: KindMirror, Name: "nodejs"}, Field: "update_schedule", Schedule: daily, FirstSeen: week, LastSuccess: week},
		{Resource: ResourceRef{Kind: KindMirror, Name: "nodejs"}, Field: "snapshot_schedule", Schedule: daily, FirstSeen: week, LastSuccess: utc(2026, 11, 27, 12, 0, 3)},
		{Resource: ResourceRef{Kind: KindLocalRepo, Name: "windmaker"}, Field: "snapshot_schedule", Schedule: daily, FirstSeen: week},
	}

	due := DueActions(context.Background(), actions, now, time.UTC)
	if len(due) != 2 || due[0].Field != "update_schedule" || due[1].Resource.Name != "windmaker" {
		t.Fatalf("got %+v, want the first and the third actions", due)
	}

	spans := recorder.Ended()
	if len(spans) != 1 || spans[0].Name() != "DueActions" {
		t.Fatalf("got spans %v, want one DueActions span", spans)
	}
	counts := map[string]int64{}
	for _, attribute := range spans[0].Attributes() {
		counts[string(attribute.Key)] = attribute.Value.AsInt64()
	}
	if counts[attributeActionsCount] != 3 || counts[attributeActionsDue] != 2 {
		t.Fatalf("got counts %v, want 3 actions and 2 due", counts)
	}

	if due := DueActions(context.Background(), nil, now, time.UTC); due != nil {
		t.Fatalf("got %+v without actions", due)
	}
}

// TestScheduleValues checks the explicit lists of values of a parsed
// schedule, in increasing order, which the systemd timer writes, with
// Sunday written as 7 listed as 0.
//
// This test was written by an AI agent (Claude).
func TestScheduleValues(t *testing.T) {
	parsed, err := Schedule{Weekday: "5,7,1-2", Hour: "*/6", Minute: "45,0-30/15"}.Parse()
	if err != nil {
		t.Fatal(err)
	}
	if got := parsed.Weekdays(); !slices.Equal(got, []int{0, 1, 2, 5}) {
		t.Fatalf("weekdays %v", got)
	}
	if got := parsed.Hours(); !slices.Equal(got, []int{0, 6, 12, 18}) {
		t.Fatalf("hours %v", got)
	}
	if got := parsed.Minutes(); !slices.Equal(got, []int{0, 15, 30, 45}) {
		t.Fatalf("minutes %v", got)
	}
	if got := (ParsedSchedule{}).Minutes(); len(got) != 0 {
		t.Fatalf("empty schedule: %v", got)
	}
}
