package domain

import (
	"context"
	"errors"
	"fmt"
	"math"
	"math/bits"
	"strconv"
	"strings"
	"time"

	"go.opentelemetry.io/otel/attribute"
)

// ScheduleField names one of the three fields of a schedule (decision 0003).
//
// This type was written by an AI agent (Claude).
type ScheduleField string

// The three fields of a schedule, with the names of the configuration.
const (
	// ScheduleWeekday is the weekday field, from 0 to 7, where both 0 and 7
	// are Sunday.
	ScheduleWeekday ScheduleField = "weekday"
	// ScheduleHour is the hour field, from 0 to 23.
	ScheduleHour ScheduleField = "hour"
	// ScheduleMinute is the minute field, from 0 to 59.
	ScheduleMinute ScheduleField = "minute"
)

// Reasons why a schedule field is not valid, as InvalidScheduleError
// reports them (decision 0003).
const (
	reasonMissing      = "the field is missing"
	reasonSyntax       = "it does not follow the syntax of a schedule field"
	reasonOutOfRange   = "a value is out of range"
	reasonInverseRange = "the start of the range is greater than its end"
	reasonZeroStep     = "the step is 0"
)

// InvalidScheduleError reports a field of a schedule that is not valid:
// missing, out of range, with a range whose start is greater than its end,
// with a step of 0, or not following the syntax of decision 0003. Where the
// schedule is in the configuration is added by the configuration checks.
//
// This type was written by an AI agent (Claude).
type InvalidScheduleError struct {
	// Field is the field that is not valid.
	Field ScheduleField
	// Value is the part of the field that is not valid: one element of a
	// list, or the whole field when it is missing.
	Value string
	// Reason says what is wrong with it.
	Reason string
}

// Error returns the message of the error.
//
// This function was written by an AI agent (Claude).
func (e *InvalidScheduleError) Error() string {
	return fmt.Sprintf("invalid %s %q: %s", e.Field, e.Value, e.Reason)
}

// fieldRange is the range of values that a schedule field accepts.
//
// This type was written by an AI agent (Claude).
type fieldRange struct {
	// min is the lowest value of the field.
	min int
	// max is the highest value of the field.
	max int
}

// fieldRanges are the values that each field accepts (decision 0003). The
// weekday accepts 7 as well as 0 for Sunday.
var fieldRanges = map[ScheduleField]fieldRange{
	ScheduleWeekday: {min: 0, max: 7},
	ScheduleHour:    {min: 0, max: 23},
	ScheduleMinute:  {min: 0, max: 59},
}

// valueSet is a set of values of a schedule field, from 0 to 63: bit n is set
// when the value n is in the set.
//
// This type was written by an AI agent (Claude).
type valueSet uint64

// has reports whether the value is in the set.
//
// This function was written by an AI agent (Claude).
func (s valueSet) has(value int) bool {
	return s&(1<<uint(value)) != 0
}

// next returns the lowest value of the set that is greater than or equal to
// from, and false when there is none.
//
// This function was written by an AI agent (Claude).
func (s valueSet) next(from int) (int, bool) {
	rest := s >> uint(from)
	if rest == 0 {
		return 0, false
	}
	return from + bits.TrailingZeros64(uint64(rest)), true
}

// ParsedSchedule is a schedule whose fields have been parsed into the sets of
// weekdays, hours and minutes it matches. A schedule has an occurrence at
// every minute whose weekday, hour and minute are in the three sets
// (decision 0003). It is only built by Schedule.Parse: its zero value
// matches nothing.
//
// This type was written by an AI agent (Claude).
type ParsedSchedule struct {
	// weekdays are the matching weekdays, 0 (Sunday) to 6. A 7 written in
	// the configuration is stored as 0.
	weekdays valueSet
	// hours are the matching hours, 0 to 23.
	hours valueSet
	// minutes are the matching minutes, 0 to 59.
	minutes valueSet
}

// Parse parses the three fields of the schedule (decision 0003). Each field
// is a list, separated by commas, of elements of the cron syntax: "*", a
// number, a range such as "1-5", or a step over "*" or over a range, such as
// "*/15" or "0-30/10". The error reports every element that is not valid in
// any of the fields, joined with errors.Join, each one as an
// *InvalidScheduleError (REQ-014). Since every schedule covers a whole week,
// a schedule that parses has at least one occurrence each week (REQ-028).
//
// This function was written by an AI agent (Claude).
func (s Schedule) Parse() (ParsedSchedule, error) {
	weekdays, weekdayErrors := parseField(ScheduleWeekday, s.Weekday)
	hours, hourErrors := parseField(ScheduleHour, s.Hour)
	minutes, minuteErrors := parseField(ScheduleMinute, s.Minute)
	if err := errors.Join(append(append(weekdayErrors, hourErrors...), minuteErrors...)...); err != nil {
		return ParsedSchedule{}, err
	}
	// Sunday may be written as 7, as in cron.
	if weekdays.has(7) {
		weekdays = weekdays&^(1<<7) | 1
	}
	return ParsedSchedule{weekdays: weekdays, hours: hours, minutes: minutes}, nil
}

// Weekdays returns the weekdays that the schedule matches, in increasing
// order, from 0 (Sunday) to 6 (Saturday).
//
// This function was written by an AI agent (Claude).
func (p ParsedSchedule) Weekdays() []int {
	return p.weekdays.values()
}

// Hours returns the hours that the schedule matches, in increasing order.
//
// This function was written by an AI agent (Claude).
func (p ParsedSchedule) Hours() []int {
	return p.hours.values()
}

// Minutes returns the minutes that the schedule matches, in increasing
// order.
//
// This function was written by an AI agent (Claude).
func (p ParsedSchedule) Minutes() []int {
	return p.minutes.values()
}

// values returns the values of the set, in increasing order.
//
// This function was written by an AI agent (Claude).
func (s valueSet) values() []int {
	var values []int
	for value, ok := s.next(0); ok; value, ok = s.next(value + 1) {
		values = append(values, value)
	}
	return values
}

// parseField parses one field of a schedule into the set of values it
// matches, and returns an error for every element of its list that is not
// valid.
//
// This function was written by an AI agent (Claude).
func parseField(field ScheduleField, text string) (valueSet, []error) {
	if text == "" {
		return 0, []error{&InvalidScheduleError{Field: field, Value: text, Reason: reasonMissing}}
	}
	var set valueSet
	var errs []error
	for element := range strings.SplitSeq(text, ",") {
		values, reason := parseElement(fieldRanges[field], element)
		if reason != "" {
			errs = append(errs, &InvalidScheduleError{Field: field, Value: element, Reason: reason})
			continue
		}
		set |= values
	}
	return set, errs
}

// parseElement parses one element of the list of a field, "*", "N", "N-M",
// "*/S" or "N-M/S", into the set of values it matches. It returns the reason
// why the element is not valid, or an empty reason.
//
// This function was written by an AI agent (Claude).
func parseElement(limits fieldRange, element string) (valueSet, string) {
	rangeText, stepText, hasStep := strings.Cut(element, "/")
	start, end, reason := parseBounds(limits, rangeText, hasStep)
	if reason != "" {
		return 0, reason
	}
	step := 1
	if hasStep {
		if step, reason = parseStep(limits, stepText); reason != "" {
			return 0, reason
		}
	}

	var set valueSet
	for value := start; value <= end; value += step {
		set |= 1 << uint(value)
	}
	return set, ""
}

// parseBounds returns the first and the last value of the part of an element
// before its step: "*", a range "N-M" or a number "N". A step alone over a
// number, such as "5/10", is not part of the syntax of decision 0003, so a
// number is only valid without a step. It returns the reason why the part is
// not valid, or an empty reason.
//
// This function was written by an AI agent (Claude).
func parseBounds(limits fieldRange, rangeText string, hasStep bool) (int, int, string) {
	if rangeText == "*" {
		return limits.min, limits.max, ""
	}
	startText, endText, isRange := strings.Cut(rangeText, "-")
	if !isRange {
		if hasStep {
			return 0, 0, reasonSyntax
		}
		value, reason := parseNumber(rangeText, limits)
		return value, value, reason
	}
	start, reason := parseNumber(startText, limits)
	if reason != "" {
		return 0, 0, reason
	}
	end, reason := parseNumber(endText, limits)
	if reason != "" {
		return 0, 0, reason
	}
	if start > end {
		return 0, 0, reasonInverseRange
	}
	return start, end, ""
}

// parseStep parses the step of an element, which has to be greater than 0.
// A step larger than the field, as cron allows, only keeps the start of the
// range; it is capped so that the loop over the values never overflows. It
// returns the reason why the step is not valid, or an empty reason.
//
// This function was written by an AI agent (Claude).
func parseStep(limits fieldRange, stepText string) (int, string) {
	step, reason := parseNumber(stepText, fieldRange{min: 0, max: math.MaxInt})
	if reason != "" {
		return 0, reason
	}
	if step == 0 {
		return 0, reasonZeroStep
	}
	return min(step, limits.max+1), ""
}

// parseNumber parses a whole number written with decimal digits only, and
// checks that it is within the limits. It returns the reason why it is not
// valid, or an empty reason.
//
// This function was written by an AI agent (Claude).
func parseNumber(text string, limits fieldRange) (int, string) {
	if text == "" || strings.Trim(text, "0123456789") != "" {
		return 0, reasonSyntax
	}
	value, err := strconv.Atoi(text)
	if err != nil || value < limits.min || value > limits.max {
		// The only error left is a number too large for an int.
		return 0, reasonOutOfRange
	}
	return value, ""
}

// Next returns the first occurrence of the schedule after the given moment,
// as an instant, with the schedule read in the time zone loc, and false when
// the schedule has no occurrence, which only happens with the zero value.
//
// The occurrence is found from the fields, without walking through every
// minute: the first matching wall clock minute is found day by day, and
// turned into an instant. Daylight saving changes follow the rule of cron
// (decision 0003): a wall clock time that the clock skips runs right after
// the change, and a wall clock time that happens twice runs only once, at its
// first occurrence. Several skipped times all run at the same instant, and
// the minutes of the second pass of a repeated hour are passed over, which
// takes at most one turn of the loop per minute of that hour.
//
// This function was written by an AI agent (Claude).
func (p ParsedSchedule) Next(after time.Time, loc *time.Location) (time.Time, bool) {
	from := wallClock(after, loc)
	for {
		minute, ok := p.nextWallClock(from)
		if !ok {
			return time.Time{}, false
		}
		if instant := runInstant(minute, loc); instant.After(after) {
			return instant, true
		}
		from = minute.Add(time.Minute)
	}
}

// HasOccurrence reports whether the schedule, read in the time zone loc, has
// an occurrence after from and not later than to.
//
// This function was written by an AI agent (Claude).
func (p ParsedSchedule) HasOccurrence(from, to time.Time, loc *time.Location) bool {
	next, ok := p.Next(from, loc)
	return ok && !next.After(to)
}

// nextWallClock returns the first wall clock minute, not earlier than from,
// whose weekday, hour and minute match the schedule. Wall clock minutes are
// written as times in UTC with the date, hour and minute of the wall clock,
// so that adding a day or a minute to them never meets a daylight saving
// change. It looks at one week and a day at most, since the matching
// weekdays repeat every week; it returns false when nothing matches.
//
// This function was written by an AI agent (Claude).
func (p ParsedSchedule) nextWallClock(from time.Time) (time.Time, bool) {
	day := time.Date(from.Year(), from.Month(), from.Day(), 0, 0, 0, 0, time.UTC)
	fromHour, fromMinute := from.Hour(), from.Minute()
	for range 8 {
		if p.weekdays.has(int(day.Weekday())) {
			if hour, minute, ok := p.firstTime(fromHour, fromMinute); ok {
				return day.Add(time.Duration(hour)*time.Hour + time.Duration(minute)*time.Minute), true
			}
		}
		// The following days are looked at from their first minute.
		day = day.AddDate(0, 0, 1)
		fromHour, fromMinute = 0, 0
	}
	return time.Time{}, false
}

// firstTime returns the first matching hour and minute of a day that is not
// earlier than fromHour:fromMinute, and false when the rest of the day has
// none.
//
// This function was written by an AI agent (Claude).
func (p ParsedSchedule) firstTime(fromHour, fromMinute int) (int, int, bool) {
	for hour, ok := p.hours.next(fromHour); ok; hour, ok = p.hours.next(hour + 1) {
		// Only the hour where the search starts begins after its minute 0.
		from := 0
		if hour == fromHour {
			from = fromMinute
		}
		if minute, ok := p.minutes.next(from); ok {
			return hour, minute, true
		}
	}
	return 0, 0, false
}

// wallClock returns the wall clock minute of the instant t in the time zone
// loc, as a time in UTC with that date, hour and minute.
//
// This function was written by an AI agent (Claude).
func wallClock(t time.Time, loc *time.Location) time.Time {
	local := t.In(loc)
	return time.Date(local.Year(), local.Month(), local.Day(), local.Hour(), local.Minute(), 0, 0, time.UTC)
}

// runInstant returns the instant at which an occurrence at the wall clock
// minute runs in the time zone loc, following the rule of cron for daylight
// saving changes (decision 0003):
//
//   - A wall clock time that happens once runs at that instant.
//   - A wall clock time that happens twice, because the clock goes back,
//     runs at its first occurrence, the earlier instant.
//   - A wall clock time that does not exist, because the clock jumps forward,
//     runs right after the change: at the instant of the change.
//
// The offsets from UTC that can apply are those of the zone a day before and
// a day after the wall clock time: each one gives a candidate instant, which
// is kept when the zone gives it back that wall clock time. Time zones change
// their offset far less often than once a day, so there are no others.
//
// This function was written by an AI agent (Claude).
func runInstant(minute time.Time, loc *time.Location) time.Time {
	_, offsetBefore := minute.Add(-day).In(loc).Zone()
	_, offsetAfter := minute.Add(day).In(loc).Zone()

	var first time.Time
	for _, offset := range []int{offsetBefore, offsetAfter} {
		candidate := minute.Add(-time.Duration(offset) * time.Second)
		if wallClock(candidate, loc).Equal(minute) && (first.IsZero() || candidate.Before(first)) {
			first = candidate
		}
	}
	if !first.IsZero() {
		return first
	}

	// The clock skipped this wall clock time: it jumped from offsetBefore to
	// a greater offsetAfter. The instant read with the offset before the
	// change is already after it, so the change is where its zone period
	// starts.
	start, _ := minute.Add(-time.Duration(offsetBefore) * time.Second).In(loc).ZoneBounds()
	return start
}

// ScheduledAction is a scheduled action of a resource, such as a mirror
// update or a snapshot, with its schedule and what the state file records
// about it (decision 0007).
//
// This type was written by an AI agent (Claude).
type ScheduledAction struct {
	// Resource is the resource the action belongs to.
	Resource ResourceRef
	// Field is the configuration field of the schedule, such as
	// update_schedule, snapshot_schedule or snapshot_clean_schedule, which
	// names the action in the state file.
	Field string
	// Schedule is the schedule of the action.
	Schedule ParsedSchedule
	// FirstSeen is when an execution found the action in the configuration
	// for the first time.
	FirstSeen time.Time
	// LastSuccess is when the action last succeeded. It is the zero time
	// until the action succeeds for the first time.
	LastSuccess time.Time
}

// Due reports whether the action is due at the moment now, with its schedule
// read in the time zone loc (REQ-088, decision 0007): its schedule has an
// occurrence after its last success and not later than now. An action that
// never succeeded waits for the first occurrence after it was first seen.
// However many occurrences have passed, the action is due once.
//
// This function was written by an AI agent (Claude).
func (a ScheduledAction) Due(now time.Time, loc *time.Location) bool {
	since := a.LastSuccess
	if since.IsZero() {
		since = a.FirstSeen
	}
	return a.Schedule.HasOccurrence(since, now, loc)
}

// DueActions returns the actions that are due at the moment now, in the
// order given, with the schedules read in the time zone loc (REQ-088).
//
// This function was written by an AI agent (Claude).
func DueActions(ctx context.Context, actions []ScheduledAction, now time.Time, loc *time.Location) []ScheduledAction {
	ctx, span, log := startSpan(ctx, "DueActions", attribute.Int(attributeActionsCount, len(actions)))
	defer span.End()

	var due []ScheduledAction
	for _, action := range actions {
		if action.Due(now, loc) {
			log.DebugContext(ctx, "scheduled action is due", logKeyResource, action.Resource.String(), logKeyAction, action.Field)
			due = append(due, action)
		}
	}
	span.SetAttributes(attribute.Int(attributeActionsDue, len(due)))
	return due
}
