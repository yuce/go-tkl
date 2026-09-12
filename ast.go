package tickle

import (
	"strings"
	"time"
)

// valueType represents the type of a Tickle value
type valueType int

const (
	typeInt64 valueType = iota
	typeUint64
	typeFloat64
	typeString
	typeBool
	typeDuration
	typeMap
	typeList
	typeFormat
)

// value represents a Tickle configuration value
type value struct {
	typ      valueType
	int64    int64
	uint64   uint64
	float64  float64
	str      string
	bool     bool
	duration time.Duration
	m        *Map
	list     *List
	format   *formatString
	rendered bool // set once a format value has been rendered to a string
	// replace installs the rendered text. dropped tells whether the value must be
	// removed from its enclosing map or list because a placeholder had no value.
	// It is only set for pending format values.
	replace  func(text string, dropped bool)
	rootKeys []string // top-level keys through which this value is reachable
	location Location
}

// formatPart is a single segment of a format string: either literal text or a
// placeholder reference. Exactly one of text/name is meaningful, as indicated by
// the kind field.
type formatPartKind int

const (
	partText formatPartKind = iota
	partPlaceholder
)

type formatPart struct {
	kind formatPartKind
	text string // literal text when kind == partText
	name string // placeholder name when kind == partPlaceholder
}

// formatString is the parsed representation of a Tickle format string, such as
// f"Hello $(name)". Parts are stored in source order.
type formatString struct {
	parts []formatPart
}

// formatToken carries a format string together with the location where it
// starts, so that the parser can report errors precisely.
type formatToken struct {
	fs  *formatString
	loc Location
}

// hasPlaceholder reports whether the format string contains at least one
// placeholder.
func (fs *formatString) hasPlaceholder() bool {
	for _, p := range fs.parts {
		if p.kind == partPlaceholder {
			return true
		}
	}
	return false
}

// Location stores the position in the source file
type Location struct {
	Line   int
	Column int
}

// Map represents a Tickle map (key-value pairs)
type Map struct {
	Entries []*MapEntry
	// index for fast key lookup
	index map[string]int
}

// newMap creates a new Map
func newMap() *Map {
	return &Map{
		Entries: make([]*MapEntry, 0),
		index:   make(map[string]int),
	}
}

// get retrieves a value by key
func (m *Map) get(key string) (*value, bool) {
	if idx, ok := m.index[key]; ok {
		return m.Entries[idx].value, true
	}
	return nil, false
}

// has checks if a key exists
func (m *Map) has(key string) bool {
	_, ok := m.index[key]
	return ok
}

// entry retrieves the map entry for a key, allowing callers to replace its
// value in place.
func (m *Map) entry(key string) (*MapEntry, bool) {
	if idx, ok := m.index[key]; ok {
		return m.Entries[idx], true
	}
	return nil, false
}

// MapEntry represents a single key-value pair in a map
type MapEntry struct {
	Key      string
	value    *value
	location Location
	// dottedKey holds the parsed key path for entries whose value is a pending
	// format string, so that the enclosing map can reserve it.
	dottedKey *DottedKey
}

// List represents a Tickle list (array of values)
type List struct {
	items   []*value
	removed map[int]bool // indexes dropped while rendering format strings
}

// newList creates a new List
func newList() *List {
	return &List{
		items: make([]*value, 0),
	}
}

// append adds a value to the list
func (l *List) append(v *value) {
	l.items = append(l.items, v)
}

// markRemoved records that the item at index i must be dropped from the list.
func (l *List) markRemoved(i int) {
	if l.removed == nil {
		l.removed = make(map[int]bool)
	}
	l.removed[i] = true
}

// removeKeys deletes the entries whose keys are present in the given set,
// preserving the order of the remaining entries.
func (m *Map) removeKeys(keys map[string]bool) {
	if len(keys) == 0 {
		return
	}
	kept := make([]*MapEntry, 0, len(m.Entries))
	for _, entry := range m.Entries {
		if keys[entry.Key] {
			delete(m.index, entry.Key)
			continue
		}
		kept = append(kept, entry)
	}
	m.Entries = kept
	// Rebuild the index since positions shifted.
	for i, entry := range m.Entries {
		m.index[entry.Key] = i
	}
}

// DottedKey represents a key like "key1.key2.key3"
type DottedKey struct {
	Parts    []string
	Location Location
}

// TypeError is returned when a value type changes during map update
type TypeError struct {
	Key      string
	Location Location
}

func (e *TypeError) Error() string {
	return "type error: cannot change type of key '" + e.Key + "'"
}

// DuplicateKeyError is returned when a key is specified more than once
type DuplicateKeyError struct {
	Key      string
	Location Location
}

func (e *DuplicateKeyError) Error() string {
	return "duplicate key: '" + e.Key + "'"
}

// ParseError represents a parsing error
type ParseError struct {
	Message  string
	Location Location
}

func (e *ParseError) Error() string {
	return e.Message
}

// Helper functions to create values

func newInt64Value(v int64, loc Location) *value {
	return &value{typ: typeInt64, int64: v, location: loc}
}

func newUint64Value(v uint64, loc Location) *value {
	return &value{typ: typeUint64, uint64: v, location: loc}
}

func newFloat64Value(v float64, loc Location) *value {
	return &value{typ: typeFloat64, float64: v, location: loc}
}

func newStringValue(v string, loc Location) *value {
	return &value{typ: typeString, str: v, location: loc}
}

func newBoolValue(v bool, loc Location) *value {
	return &value{typ: typeBool, bool: v, location: loc}
}

func newMapValue(m *Map, loc Location) *value {
	return &value{typ: typeMap, m: m, location: loc}
}

func newListValue(l *List, loc Location) *value {
	return &value{typ: typeList, list: l, location: loc}
}

func newDurationValue(d time.Duration, loc Location) *value {
	return &value{typ: typeDuration, duration: d, location: loc}
}

func newFormatValue(fs *formatString, loc Location) *value {
	return &value{typ: typeFormat, format: fs, location: loc}
}

// pending reports whether the value is a format string that has not been
// rendered yet.
func (v *value) pending() bool {
	return v != nil && v.typ == typeFormat && !v.rendered
}

// render turns a pending format value into the plain string produced by
// resolving its placeholders.
func (v *value) render(text string) {
	v.typ = typeString
	v.str = text
	v.format = nil
	v.replace = nil
	v.rootKeys = nil
	v.rendered = true
}

// toNative converts a Map to map[string]any
func (m *Map) toNative() map[string]any {
	result := make(map[string]any, len(m.Entries))
	for _, entry := range m.Entries {
		if entry.value != nil {
			result[entry.Key] = entry.value.toNative()
		}
	}
	return result
}

// toNative converts a value to its native Go type
func (v *value) toNative() any {
	if v == nil {
		return nil
	}
	switch v.typ {
	case typeInt64:
		return v.int64
	case typeUint64:
		return v.uint64
	case typeFloat64:
		return v.float64
	case typeString:
		return v.str
	case typeBool:
		return v.bool
	case typeDuration:
		return v.duration
	case typeMap:
		return v.m.toNative()
	case typeList:
		return v.list.toNative()
	case typeFormat:
		// A format value that reaches this point was not rendered (which only
		// happens if the caller bypassed Parse); expose its literal text so that
		// nothing is silently lost.
		return v.format.literalText()
	default:
		return nil
	}
}

// literalText returns the format string with placeholders left in their source
// form. It is used as a fallback when a format value is never rendered.
func (fs *formatString) literalText() string {
	var sb strings.Builder
	for _, p := range fs.parts {
		if p.kind == partPlaceholder {
			sb.WriteString("$(")
			sb.WriteString(p.name)
			sb.WriteString(")")
			continue
		}
		sb.WriteString(p.text)
	}
	return sb.String()
}

// toNative converts a List to []any
func (l *List) toNative() []any {
	result := make([]any, 0, len(l.items))
	for i, item := range l.items {
		if item == nil || l.removed[i] {
			continue
		}
		result = append(result, item.toNative())
	}
	return result
}
