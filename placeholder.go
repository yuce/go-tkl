package tkl

import (
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// Resolver resolves placeholder names to their values. It is called for every
// placeholder encountered while parsing, with the placeholder name as its only
// argument. The second return value reports whether a value was found for the
// given name.
type Resolver func(name string) (value any, ok bool)

// StringResolver resolves placeholder names to string values. It is called for
// every placeholder encountered while parsing, with the placeholder name as its
// only argument. The second return value reports whether a value was found for
// the given name.
//
// The returned string is converted to the Tickle value type it spells - the
// string is parsed with the same grammar as a value in the configuration
// itself, so "12" becomes an integer, "12h" a duration, "true" a boolean and
// anything else a string. The string resolver is only supported for primitive
// values: returning a map or a list - including by writing one, such as
// "{a: 1}" - is an error.
type StringResolver func(name string) (value string, ok bool)

// newValueFromAny converts an arbitrary Go value into a Tickle value. It is
// used to convert values returned by a Resolver for placeholders.
//
// Slices and arrays are converted to Tickle lists and maps to Tickle maps,
// recursively: the elements and values may themselves be slices, arrays or
// maps, or any of the scalar types listed below. A slice or map whose
// elements or values have an unsupported type is an error, as is a map with
// non-string keys.
func newValueFromAny(v any, loc Location) (*value, error) {
	// Containers are handled through reflection: any slice, array or map is
	// accepted, not just the exact []any and map[string]any types, and their
	// elements and values are converted recursively.
	rv := reflect.ValueOf(v)
	switch rv.Kind() {
	case reflect.Slice, reflect.Array:
		if rv.Kind() == reflect.Slice && rv.IsNil() {
			// A nil slice is an empty list, like any other empty one.
			return newListValue(newList(), loc), nil
		}
		l := newList()
		for i := 0; i < rv.Len(); i++ {
			item, err := newValueFromAny(rv.Index(i).Interface(), loc)
			if err != nil {
				return nil, err
			}
			l.append(item)
		}
		return newListValue(l, loc), nil
	case reflect.Map:
		if rv.Type().Key().Kind() != reflect.String {
			return nil, fmt.Errorf("unsupported type %T: maps with non-string keys are not supported", v)
		}
		m := newMap()
		iter := rv.MapRange()
		for iter.Next() {
			elem, err := newValueFromAny(iter.Value().Interface(), loc)
			if err != nil {
				return nil, err
			}
			m.set(iter.Key().String(), elem, loc)
		}
		return newMapValue(m, loc), nil
	}

	// A map with a string key type that is not string - a named string type -
	// is converted through its keys' string values above; anything else falls
	// through to the scalar cases, which switch on the concrete type.
	switch t := v.(type) {
	case nil:
		return newStringValue("", loc), nil
	case bool:
		return newBoolValue(t, loc), nil
	case int:
		return newInt64Value(int64(t), loc), nil
	case int8:
		return newInt64Value(int64(t), loc), nil
	case int16:
		return newInt64Value(int64(t), loc), nil
	case int32:
		return newInt64Value(int64(t), loc), nil
	case int64:
		return newInt64Value(t, loc), nil
	case uint:
		return newUint64Value(uint64(t), loc), nil
	case uint8:
		return newUint64Value(uint64(t), loc), nil
	case uint16:
		return newUint64Value(uint64(t), loc), nil
	case uint32:
		return newUint64Value(uint64(t), loc), nil
	case uint64:
		return newUint64Value(t, loc), nil
	case float32:
		return newFloat64Value(float64(t), loc), nil
	case float64:
		return newFloat64Value(t, loc), nil
	case string:
		return newStringValue(t, loc), nil
	case time.Duration:
		return newDurationValue(t, loc), nil
	default:
		return nil, fmt.Errorf("unsupported type %T", v)
	}
}

// parseStringValue parses the string returned by a StringResolver into a Tickle
// value, using the same value grammar as the configuration itself: the string
// is lexed as a whole value, so "12" becomes an integer, "12h" a duration,
// "true" a boolean, a quoted string a string, and anything that is not a valid
// single value an error. Only primitive values are supported; a map or a list -
// written as "{...}" or "[...]" - is rejected.
//
// The parse runs over the string rather than the configuration file, so the
// positions reported by its lexer would point into the resolver's string, which
// means nothing to the reader of the configuration: only the message of an
// error is kept, and the value is placed at loc, the placeholder's own
// position.
func parseStringValue(s string, loc Location) (*value, error) {
	// A container may only appear wrapped in a quoted string, since a bare
	// "{" or "[" is never a complete value on its own. Check for it before
	// lexing, so "{a: 1}" is rejected as a container rather than reported as
	// a syntax error at the colon.
	if s == "" {
		return nil, fmt.Errorf("empty value")
	}
	if r, _ := utf8.DecodeRuneInString(s); r == '{' || r == '[' {
		return nil, fmt.Errorf("maps and lists are not supported by a string resolver; got %q", s)
	}

	lexer := NewLexer(s)
	// A sign only starts a number in a value position, and the mini lexer
	// starts at the beginning of the string, which is not one by its own
	// reckoning. Prime lastTok with a token that accepts a value - COLON -
	// so a leading sign is lexed as the start of a number, exactly as it
	// would be after "a: " in the configuration. The sign rules of the
	// number lexer (no sign on prefixed or suffixed numbers) then apply
	// unchanged.
	lexer.lastTok = COLON
	lval := &yySymType{}
	if tok := lexer.Lex(lval); tok == 0 {
		// The lexer already recorded the error; only its message is kept.
		if lexer.err != nil {
			return nil, fmt.Errorf("%s", lexer.err.(*ParseError).Message)
		}
		return nil, fmt.Errorf("empty value")
	}
	if lexer.Lex(lval) != 0 {
		// More than one value: the string does not spell a single value.
		// A complete parse stops at the first value; trailing content is
		// only possible for tokens that Lex did not consume fully, e.g.
		// an identifier followed by junk.
		return nil, fmt.Errorf("expected a single value, got %q", s)
	}
	switch lexer.lastTok {
	case STRING:
		return newStringValue(lval.str, loc), nil
	case INT64:
		return newInt64Value(lval.int64Val, loc), nil
	case UINT64:
		return newUint64Value(lval.uint64Val, loc), nil
	case FLOAT64:
		return newFloat64Value(lval.float64Val, loc), nil
	case BOOL:
		return newBoolValue(lval.boolVal, loc), nil
	case DURATION:
		return newDurationValue(lval.durationVal, loc), nil
	case IDENT:
		// A bare word is a string, like any other text that is not a
		// number, a duration or a boolean.
		return newStringValue(lval.str, loc), nil
	default:
		return nil, fmt.Errorf("%q is not a valid value", s)
	}
}

// registerPlaceholder records a placeholder for deferred resolution and returns
// the value that stands in its place inside the syntax tree. Resolution happens
// once the whole file has been parsed, so that default placeholder values
// defined after the use site are taken into account.
//
// Like a format value, a pending placeholder is wired up to the place it was
// stored in: bindSlot for a map entry, registerListItems for a list item.
func (l *Lexer) registerPlaceholder(name string, loc Location) *value {
	slot := &value{typ: typePlaceholder, name: name, location: loc}
	l.pendingPlaceholders = append(l.pendingPlaceholders, slot)
	return slot
}

// resolvePlaceholders resolves every pending placeholder and installs the
// result where the placeholder value sits. Entries and list items whose
// placeholder has no value are removed.
func (l *Lexer) resolvePlaceholders() error {
	dropped := make([]*value, 0)
	for _, slot := range l.pendingPlaceholders {
		v, err := l.resolvePlaceholder(slot.name, slot.location)
		if err != nil {
			return err
		}
		if v == nil {
			// Missing value: the whole entry is dropped.
			dropped = append(dropped, slot)
			continue
		}
		slot.replace(v, false)
	}
	for _, slot := range dropped {
		slot.replace(nil, true)
	}
	return nil
}

// renderFormat resolves every placeholder of a format string and concatenates
// the results with the literal text. A resolved value is rendered as its string
// form; durations use Go's own formatting (e.g. "1.5s"), numbers are formatted
// without exponents.
//
// When a placeholder has no value, the second return value is false, which means
// the enclosing entry or list item must be removed. If no resolver is configured
// at all, an error is returned instead, matching the behaviour of plain
// placeholders.
//
// loc is the position the format string was written at. Rendering happens after
// the whole file has been read, when there is no lexer position left to report,
// so every error about this format string must use loc: the format string's own
// position, not wherever the lexer happens to have reached.
func (l *Lexer) renderFormat(fs *formatString, loc Location) (string, bool, error) {
	var sb strings.Builder
	for _, part := range fs.parts {
		if part.kind == partText {
			sb.WriteString(part.text)
			continue
		}
		v, err := l.resolvePlaceholder(part.name, loc)
		if err != nil {
			return "", false, err
		}
		if v == nil {
			// Missing value: the whole entry is dropped.
			return "", false, nil
		}
		if v.typ == typeMap || v.typ == typeList {
			return "", false, atLocation(loc, fmt.Sprintf("placeholder %q cannot be used in a format string: maps and lists are not allowed", part.name))
		}
		sb.WriteString(formatRendered(v))
	}
	return sb.String(), true, nil
}

// registerFormat records a format string for deferred rendering and returns the
// value that stands in its place inside the syntax tree. Rendering happens once
// the whole file has been parsed, so that default placeholder values defined
// after the use site are taken into account.
//
// A format value is rendered into the place it was stored in, which the parser
// records when it stores it: bindFormatSlot for a map entry, registerListItems
// for a list item.
func (l *Lexer) registerFormat(fs *formatString, loc Location) *value {
	slot := newFormatValue(fs, loc)
	l.pendingFormats = append(l.pendingFormats, slot)
	return slot
}

// renderFormats resolves every pending value - plain placeholders first, then
// format strings - and installs the result where each one sits. Entries and list
// items whose placeholders have no value are removed.
//
// Placeholders go first because a format string substitutes the resolved values
// as text, so a default value that is itself a placeholder must already hold an
// ordinary value by the time a format string reads it.
func (l *Lexer) renderFormats() error {
	if err := l.resolvePlaceholders(); err != nil {
		return err
	}
	dropped := make([]*value, 0)
	for _, slot := range l.pendingFormats {
		text, ok, err := l.renderFormat(slot.format, slot.location)
		if err != nil {
			return err
		}
		if !ok {
			dropped = append(dropped, slot)
			continue
		}
		slot.replace(newStringValue(text, slot.location), false)
	}
	for _, slot := range dropped {
		slot.replace(nil, true)
	}
	return nil
}

// formatRendered converts a scalar Tickle value to the text substituted into a
// format string.
func formatRendered(v *value) string {
	switch v.typ {
	case typeInt64:
		return strconv.FormatInt(v.int64, 10)
	case typeUint64:
		return strconv.FormatUint(v.uint64, 10)
	case typeFloat64:
		return strconv.FormatFloat(v.float64, 'f', -1, 64)
	case typeBool:
		return strconv.FormatBool(v.bool)
	case typeDuration:
		return v.duration.String()
	default: // typeString and anything else
		return v.str
	}
}
