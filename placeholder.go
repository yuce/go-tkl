package tickle

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Resolver resolves placeholder names to their values. It is called for every
// placeholder encountered while parsing, with the placeholder name as its only
// argument. The second return value reports whether a value was found for the
// given name.
type Resolver func(name string) (value any, ok bool)

// newValueFromAny converts an arbitrary Go value into a Tickle value. It is
// used to convert values returned by a Resolver for placeholders.
func newValueFromAny(v any, loc Location) (*value, error) {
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
