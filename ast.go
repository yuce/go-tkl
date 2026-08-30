package tickle

import "time"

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
	location Location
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

// MapEntry represents a single key-value pair in a map
type MapEntry struct {
	Key      string
	value    *value
	location Location
}

// List represents a Tickle list (array of values)
type List struct {
	items []*value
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
	default:
		return nil
	}
}

// toNative converts a List to []any
func (l *List) toNative() []any {
	result := make([]any, 0, len(l.items))
	for _, item := range l.items {
		if item != nil {
			result = append(result, item.toNative())
		}
	}
	return result
}
