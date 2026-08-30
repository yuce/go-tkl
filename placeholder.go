package tickle

import (
	"fmt"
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
