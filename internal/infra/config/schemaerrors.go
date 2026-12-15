package config

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/a-castellano/apothikarios/internal/domain"
	"github.com/santhosh-tekuri/jsonschema/v6"
	"github.com/santhosh-tekuri/jsonschema/v6/kind"
	"golang.org/x/text/language"
	"golang.org/x/text/message"
)

// SchemaError reports a configuration file that does not follow the schema
// (decision 0004). It holds every problem, not only the first one (REQ-014),
// each one naming the resource and the property where it is (REQ-013).
//
// This type was written by an AI agent (Claude).
type SchemaError struct {
	// Path is the path of the configuration file.
	Path string
	// Errors are the problems, sorted by their message so that they always
	// come out in the same order.
	Errors []*domain.ConfigurationError
}

// Error returns the message of the error: the path of the file and one line
// per problem.
//
// This function was written by an AI agent (Claude).
func (e *SchemaError) Error() string {
	var text strings.Builder
	fmt.Fprintf(&text, "the configuration file %s does not follow the schema:", e.Path)
	for _, problem := range e.Errors {
		text.WriteString("\n  - ")
		text.WriteString(problem.Error())
	}
	return text.String()
}

// Unwrap returns the problems, so that errors.As finds each one.
//
// This function was written by an AI agent (Claude).
func (e *SchemaError) Unwrap() []error {
	errs := make([]error, 0, len(e.Errors))
	for _, problem := range e.Errors {
		errs = append(errs, problem)
	}
	return errs
}

// resourceMaps are the top-level keys whose entries are resources, and the
// kind of those resources.
var resourceMaps = map[string]domain.ResourceKind{
	"local_repos":  domain.KindLocalRepo,
	"mirrors":      domain.KindMirror,
	"merges":       domain.KindMerge,
	"publications": domain.KindPublication,
}

// nameMaps are the places of the schema, as JSON pointers, of the maps keyed
// by names. They check their names with patternProperties and
// additionalProperties: false instead of propertyNames, because of a bug of
// the validator (see the $comment of the name definition in the schema), so
// the validator reports an invalid name as an additional property. A test
// checks that every patternProperties of the schema is listed here.
var nameMaps = map[string]bool{
	"/properties/local_repos":                                 true,
	"/properties/mirrors":                                     true,
	"/properties/merges":                                      true,
	"/properties/publications":                                true,
	"/$defs/gpg/properties/signing_keys":                      true,
	"/$defs/gpg/properties/verification_keys/properties/keys": true,
	"/$defs/webhooks/properties/endpoints":                    true,
	"/$defs/publication/properties/components":                true,
}

// exactlyOneTexts describe the oneOf of the schema that choose exactly one
// property, by the place of the oneOf.
var exactlyOneTexts = map[string]string{
	"/$defs/api":             "needs exactly one of url and socket",
	"/$defs/mergeSource":     "needs exactly one of mirror and local_repo",
	"/$defs/component":       "needs exactly one of mirror, local_repo, merge and promoted_from",
	"/$defs/verificationKey": "needs exactly one of keyserver and armored_key",
}

// scheduleFieldTexts describe what each field of a schedule accepts, by the
// place of its oneOf.
var scheduleFieldTexts = map[string]string{
	"/$defs/scheduleWeekday": "a number from 0 to 7, where 0 and 7 are Sunday, or cron field syntax with those numbers",
	"/$defs/scheduleHour":    "a number from 0 to 23, or cron field syntax with those numbers",
	"/$defs/scheduleMinute":  "a number from 0 to 59, or cron field syntax with those numbers",
}

// notTexts describe the combinations of properties that the schema forbids,
// by the place of the subschema that must not match.
var notTexts = map[string]string{
	"/$defs/snapshotTrigger/allOf/1/then":               "snapshot_schedule is not allowed with snapshot_on_new_packages",
	"/$defs/publication/allOf/0/then":                   "signing_key is not allowed with sign: false",
	"/$defs/publication/allOf/2/then":                   "update_schedule is not allowed with update_on_new_snapshot",
	"/$defs/component/dependentSchemas/pinned_snapshot": "a component with promoted_from cannot be pinned",
}

// requiredTexts describe the properties that the schema requires only in
// some cases, by the place of the required keyword.
var requiredTexts = map[string]string{
	"/$defs/snapshotTrigger/allOf/0/then":            "snapshot_schedule is required with snapshot_on_schedule",
	"/$defs/publication/allOf/0/else":                "signing_key is required unless sign is false",
	"/$defs/publication/allOf/1/then":                "update_schedule is required with update_on_schedule",
	"/$defs/snapshotSelection/allOf/0/then":          "last is required with snapshots: last",
	"/$defs/snapshotSelection/allOf/1/then":          "list is required with snapshots: list",
	"/$defs/snapshotSelection/dependentSchemas/last": "last is only allowed with snapshots: last",
	"/$defs/snapshotSelection/dependentSchemas/list": "list is only allowed with snapshots: list",
}

// constTexts describe the values that the schema requires only in some
// cases, by the place of the const keyword.
var constTexts = map[string]string{
	"/$defs/snapshotSelection/dependentSchemas/last/properties/snapshots": `must be "last" when last is given`,
	"/$defs/snapshotSelection/dependentSchemas/list/properties/snapshots": `must be "list" when list is given`,
}

// dependentTexts describe the properties that the schema allows only with
// another one, by the place of the dependentRequired keyword. %s is the
// property.
var dependentTexts = map[string]string{
	"/$defs/component": "%s is only allowed in a component whose origin is a mirror",
}

// patternTexts describe the patterns of the schema.
var patternTexts = map[string]string{
	"^/":                     "must be an absolute path",
	"^https?://.+":           "must be a URL that starts with http:// or https://",
	"^[0-9A-Fa-f]{40}$":      "must be a full fingerprint: 40 hexadecimal characters",
	"^[^~]+$":                "cannot contain ~, which separates the parts of snapshot names",
	"^(?:hkps?|https?)://.+": "must be a keyserver URL that starts with hkp://, hkps://, http:// or https://",
}

// typeNames are the words for the JSON types in messages.
var typeNames = map[string]string{
	"object":  "a map",
	"array":   "a list",
	"string":  "a string",
	"integer": "a whole number",
	"number":  "a number",
	"boolean": "true or false",
	"null":    "empty",
}

// printer prints the messages of the validator that no text of this file
// replaces.
var printer = message.NewPrinter(language.English)

// problem is a problem found in the configuration, before it is turned into
// a domain.ConfigurationError: where it is, as the keys and positions from
// the top of the file, and what it is.
//
// This type was written by an AI agent (Claude).
type problem struct {
	// location are the keys and list positions from the top of the file.
	location []string
	// text says what is wrong.
	text string
}

// schemaProblems turns the errors of the validator into configuration
// errors: one per problem, each one naming the resource and the property,
// in legible words (REQ-013), sorted by their message.
//
// This function was written by an AI agent (Claude).
func schemaProblems(document any, validation *jsonschema.ValidationError) []*domain.ConfigurationError {
	problems := collectProblems(document, validation, nil)
	errs := make([]*domain.ConfigurationError, 0, len(problems))
	for _, found := range problems {
		errs = append(errs, configurationError(document, found))
	}
	slices.SortStableFunc(errs, func(a, b *domain.ConfigurationError) int {
		return strings.Compare(a.Error(), b.Error())
	})
	return slices.CompactFunc(errs, func(a, b *domain.ConfigurationError) bool {
		return a.Error() == b.Error()
	})
}

// collectProblems walks the tree of errors of the validator. Errors that
// only group others are walked through; an error of oneOf, anyOf or not is
// one problem, described from the place of the schema where it is, since its
// inner errors only say why each alternative did not match.
//
// This function was written by an AI agent (Claude).
func collectProblems(document any, validation *jsonschema.ValidationError, problems []problem) []problem {
	place := schemaPlace(validation.SchemaURL)
	location := validation.InstanceLocation
	switch errorKind := validation.ErrorKind.(type) {
	case *kind.Schema, *kind.Reference, *kind.Group, *kind.AllOf:
		if len(validation.Causes) == 0 {
			return append(problems, problem{location, errorKind.LocalizedString(printer)})
		}
		for _, cause := range validation.Causes {
			problems = collectProblems(document, cause, problems)
		}
		return problems
	case *kind.OneOf:
		return append(problems, problem{location, oneOfText(document, place, location, errorKind)})
	case *kind.Not:
		return append(problems, problem{location, textOr(notTexts, place, "has a combination of properties that is not allowed")})
	case *kind.AdditionalProperties:
		return append(problems, additionalProblems(place, location, errorKind)...)
	default:
		return append(problems, problem{location, kindText(place, errorKind)})
	}
}

// schemaPlace returns the JSON pointer of a place of the schema, from the
// URL that the validator gives for it.
//
// This function was written by an AI agent (Claude).
func schemaPlace(schemaURL string) string {
	_, place, _ := strings.Cut(schemaURL, "#")
	return place
}

// textOr returns the text of a place, or the default text when the place
// has none.
//
// This function was written by an AI agent (Claude).
func textOr(texts map[string]string, place, fallback string) string {
	if text, found := texts[place]; found {
		return text
	}
	return fallback
}

// oneOfText describes an error of oneOf: a property that has to be exactly
// one of several, or a schedule field that is neither a number nor cron
// field syntax.
//
// This function was written by an AI agent (Claude).
func oneOfText(document any, place string, location []string, errorKind *kind.OneOf) string {
	if text, found := exactlyOneTexts[place]; found {
		return text
	}
	if text, found := scheduleFieldTexts[place]; found {
		return fmt.Sprintf("%s is not valid: it must be %s", quoteValue(valueAt(document, location)), text)
	}
	return errorKind.LocalizedString(printer)
}

// additionalProblems describes the keys that the schema does not allow in a
// map: an invalid name in a map keyed by names, or an unknown key anywhere
// else (REQ-011).
//
// This function was written by an AI agent (Claude).
func additionalProblems(place string, location []string, errorKind *kind.AdditionalProperties) []problem {
	problems := make([]problem, 0, len(errorKind.Properties))
	for _, property := range errorKind.Properties {
		switch {
		case !nameMaps[place]:
			problems = append(problems, problem{append(slices.Clone(location), property), "is not a key of the configuration"})
		case property == "":
			problems = append(problems, problem{location, "a name cannot be empty"})
		default:
			problems = append(problems, problem{location, fmt.Sprintf("the name %q is not valid: names cannot contain ~", property)})
		}
	}
	return problems
}

// kindText describes an error of a single keyword of the schema.
//
// This function was written by an AI agent (Claude).
func kindText(place string, errorKind jsonschema.ErrorKind) string {
	switch errorKind := errorKind.(type) {
	case *kind.Required:
		if text, found := requiredTexts[place]; found {
			return text
		}
		return fmt.Sprintf("%s required", plural(errorKind.Missing, "the property", "the properties", "is", "are"))
	case *kind.DependentRequired:
		if text, found := dependentTexts[place]; found {
			return fmt.Sprintf(text, errorKind.Prop)
		}
		return fmt.Sprintf("%s is only allowed with %s", errorKind.Prop, strings.Join(errorKind.Missing, " and "))
	case *kind.Type:
		return fmt.Sprintf("must be %s, not %s", typeList(errorKind.Want), typeName(errorKind.Got))
	case *kind.Enum:
		return fmt.Sprintf("%s is not valid: it must be one of %s", quoteValue(errorKind.Got), quoteValues(errorKind.Want))
	case *kind.Const:
		return textOr(constTexts, place, "must be "+quoteValue(errorKind.Want))
	case *kind.Pattern:
		return fmt.Sprintf("%q is not valid: it %s", errorKind.Got, textOr(patternTexts, errorKind.Want, "does not match the pattern "+errorKind.Want))
	case *kind.MinLength:
		return "cannot be empty"
	case *kind.MinItems:
		return fmt.Sprintf("needs at least %d %s", errorKind.Want, pluralWord(errorKind.Want, "item", "items"))
	case *kind.MinProperties:
		if place == "/$defs/retention" {
			return "needs keep_last, keep_days or both"
		}
		return fmt.Sprintf("needs at least %d %s", errorKind.Want, pluralWord(errorKind.Want, "entry", "entries"))
	case *kind.Minimum:
		return fmt.Sprintf("must be at least %s", errorKind.Want.RatString())
	case *kind.Maximum:
		return fmt.Sprintf("must be at most %s", errorKind.Want.RatString())
	default:
		return errorKind.LocalizedString(printer)
	}
}

// plural joins quoted names after the singular or the plural words.
//
// This function was written by an AI agent (Claude).
func plural(names []string, singular, many, verbSingular, verbMany string) string {
	if len(names) == 1 {
		return fmt.Sprintf("%s %q %s", singular, names[0], verbSingular)
	}
	quoted := make([]string, 0, len(names))
	for _, name := range names {
		quoted = append(quoted, strconv.Quote(name))
	}
	return fmt.Sprintf("%s %s %s", many, strings.Join(quoted, ", "), verbMany)
}

// pluralWord returns the singular word for one and the plural for any other
// number.
//
// This function was written by an AI agent (Claude).
func pluralWord(count int, singular, many string) string {
	if count == 1 {
		return singular
	}
	return many
}

// typeName returns the words for a JSON type.
//
// This function was written by an AI agent (Claude).
func typeName(name string) string {
	if words, found := typeNames[name]; found {
		return words
	}
	return name
}

// typeList returns the words for several JSON types, joined with "or".
//
// This function was written by an AI agent (Claude).
func typeList(names []string) string {
	words := make([]string, 0, len(names))
	for _, name := range names {
		words = append(words, typeName(name))
	}
	return strings.Join(words, " or ")
}

// quoteValue writes a value of the file for a message: strings quoted,
// anything else as it is.
//
// This function was written by an AI agent (Claude).
func quoteValue(value any) string {
	if text, isString := value.(string); isString {
		return strconv.Quote(text)
	}
	return fmt.Sprint(value)
}

// quoteValues writes several values of the file for a message, joined with
// commas.
//
// This function was written by an AI agent (Claude).
func quoteValues(values []any) string {
	words := make([]string, 0, len(values))
	for _, value := range values {
		words = append(words, quoteValue(value))
	}
	return strings.Join(words, ", ")
}

// valueAt returns the value of the document at a location, or nil when it
// is not there.
//
// This function was written by an AI agent (Claude).
func valueAt(document any, location []string) any {
	current := document
	for _, part := range location {
		switch node := current.(type) {
		case map[string]any:
			current = node[part]
		case []any:
			index, err := strconv.Atoi(part)
			if err != nil || index < 0 || index >= len(node) {
				return nil
			}
			current = node[index]
		default:
			return nil
		}
	}
	return current
}

// configurationError turns a problem into a domain.ConfigurationError: a
// problem inside a local repo, a mirror, a merge or a publication names that
// resource and the property inside it; any other names the property from the
// top of the file.
//
// This function was written by an AI agent (Claude).
func configurationError(document any, found problem) *domain.ConfigurationError {
	location := found.location
	if len(location) >= 2 {
		if resourceKind, isResource := resourceMaps[location[0]]; isResource {
			ref := domain.ResourceRef{Kind: resourceKind, Name: location[1]}
			resource := valueAt(document, location[:2])
			return &domain.ConfigurationError{Resource: &ref, Property: propertyPath(resource, location[2:]), Problem: found.text}
		}
	}
	return &domain.ConfigurationError{Property: propertyPath(document, location), Problem: found.text}
}

// propertyPath writes a location inside a value as the domain writes
// properties: keys separated by dots and list positions in brackets, such as
// sources[1].mirror. Positions are told from keys by the value itself, so a
// key that looks like a number is still written as a key.
//
// This function was written by an AI agent (Claude).
func propertyPath(value any, location []string) string {
	var path strings.Builder
	current := value
	for _, part := range location {
		switch node := current.(type) {
		case []any:
			fmt.Fprintf(&path, "[%s]", part)
			current = valueAt(node, []string{part})
		default:
			if path.Len() > 0 {
				path.WriteByte('.')
			}
			path.WriteString(part)
			current = valueAt(current, []string{part})
		}
	}
	return path.String()
}
