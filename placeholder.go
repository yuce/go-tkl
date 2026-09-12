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

// renderFormat resolves every placeholder of a format string and concatenates
// the results with the literal text. A resolved value is rendered as its string
// form; durations use Go's own formatting (e.g. "1.5s"), numbers are formatted
// without exponents.
//
// When a placeholder has no value, the second return value is false, which means
// the enclosing entry or list item must be removed. If no resolver is configured
// at all, an error is returned instead, matching the behaviour of plain
// placeholders.
func (l *Lexer) renderFormat(fs *formatString) (string, bool, error) {
	var sb strings.Builder
	for _, part := range fs.parts {
		if part.kind == partText {
			sb.WriteString(part.text)
			continue
		}
		v, err := l.resolvePlaceholder(part.name)
		if err != nil {
			return "", false, err
		}
		if v == nil {
			// Missing value: the whole entry is dropped.
			return "", false, nil
		}
		if v.typ == typeMap || v.typ == typeList {
			return "", false, &ParseError{
				Message:  fmt.Sprintf("placeholder %q cannot be used in a format string: maps and lists are not allowed", part.name),
				Location: l.location(),
			}
		}
		sb.WriteString(formatRendered(v))
	}
	return sb.String(), true, nil
}

// registerFormat records a format string for deferred rendering and returns the
// value that stands in its place inside the syntax tree. Rendering happens once
// the whole file has been parsed, so that default placeholder values defined
// after the use site are taken into account.
func (l *Lexer) registerFormat(fs *formatString, loc Location) *value {
	slot := newFormatValue(fs, loc)
	l.pendingFormats = append(l.pendingFormats, slot)
	return slot
}

// renderFormats resolves the placeholders of every pending format string and
// installs the resulting text where the format value sits. Entries and list
// items whose format string references a missing placeholder are removed.
func (l *Lexer) renderFormats() error {
	dropped := make([]*value, 0)
	for _, slot := range l.pendingFormats {
		text, ok, err := l.renderFormat(slot.format)
		if err != nil {
			return err
		}
		if !ok {
			dropped = append(dropped, slot)
			continue
		}
		slot.replace(text, false)
	}
	for _, slot := range dropped {
		slot.replace("", true)
	}
	l.dropRoots(dropped)
	return nil
}

// dropRoots removes the top-level entries that belong to the given dropped
// format values. An entry is only removed when it still holds the unrendered
// format value, so that a key which was later overwritten by a real value is
// kept.
func (l *Lexer) dropRoots(dropped []*value) {
	keys := make(map[string]bool)
	for _, slot := range dropped {
		for _, key := range slot.rootKeys {
			entry, found := l.root.entry(key)
			if !found || entry.value != slot {
				continue
			}
			keys[key] = true
		}
	}
	l.root.removeKeys(keys)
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
