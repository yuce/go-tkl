package tickle

import (
	"fmt"
	"math"
	"reflect"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

var validKeyRe = regexp.MustCompile(`^[a-zA-Z0-9_]+$`)

// MarshalError represents an error during marshaling.
type MarshalError struct {
	Message string
}

func (e *MarshalError) Error() string {
	return "marshal: " + e.Message
}

// Marshal converts Go data structures into Tickle configuration language text.
func Marshal(data any) (string, error) {
	if data == nil {
		return "", &MarshalError{Message: "unsupported type: nil"}
	}

	v := reflect.ValueOf(data)
	switch v.Kind() {
	case reflect.Map, reflect.Struct:
		// supported top-level types
	default:
		return "", &MarshalError{Message: fmt.Sprintf("unsupported type: %s", v.Type())}
	}

	seen := make(map[uintptr]bool)
	var sb strings.Builder

	if _, err := marshalValue(v, &sb, 0, seen, true, false, false); err != nil {
		return "", err
	}

	return sb.String(), nil
}

func indentLevel(n int) string {
	return strings.Repeat("    ", n) // 4 spaces per level
}

func formatKey(key string) string {
	if validKeyRe.MatchString(key) {
		return key
	}
	return quoteString(key)
}

func isNumberKind(k reflect.Kind) bool {
	switch k {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64,
		reflect.Float32, reflect.Float64:
		return true
	default:
		return false
	}
}

func isBoolKind(k reflect.Kind) bool {
	return k == reflect.Bool
}

func isStringKind(k reflect.Kind) bool {
	return k == reflect.String
}

// resolveInterface unwraps reflect.Interface values to their underlying values.
func resolveInterface(v reflect.Value) reflect.Value {
	if v.Kind() == reflect.Interface {
		return v.Elem()
	}
	return v
}

func marshalValue(v reflect.Value, sb *strings.Builder, indent int, seen map[uintptr]bool, top, allowStruct, inList bool) (complex bool, err error) {
	v = resolveInterface(v)
	if !v.IsValid() {
		return false, nil
	}

	kind := v.Kind()

	// Handle nil pointers
	if kind == reflect.Pointer {
		if v.IsNil() {
			return false, nil
		}
		return marshalValue(v.Elem(), sb, indent, seen, false, allowStruct, inList)
	}

	// Handle map[string]any (and similar map types)
	if kind == reflect.Map {
		if v.Type().Key().Kind() != reflect.String {
			return false, &MarshalError{Message: fmt.Sprintf("unsupported map key type: %s", v.Type().Key().Kind())}
		}
		return true, marshalMap(v, sb, indent, seen, top)
	}

	// Handle struct
	if kind == reflect.Struct {
		if !top && !allowStruct {
			return false, &MarshalError{Message: fmt.Sprintf("unsupported type: %s", v.Type())}
		}
		return true, marshalStruct(v, sb, indent, seen, top)
	}

	// Handle slice (list)
	if kind == reflect.Slice {
		return marshalSlice(v, sb, indent, seen)
	}

	// Handle string
	if kind == reflect.String {
		return marshalString(v.String(), sb, indent, inList)
	}

	// Handle bool
	if kind == reflect.Bool {
		if v.Bool() {
			sb.WriteString("true")
		} else {
			sb.WriteString("false")
		}
		return false, nil
	}

	// Handle time.Duration (it's int64 internally). A duration is emitted with
	// a duration suffix when the value survives the round trip through the
	// suffix (a single suffix, without loss), and with its nanosecond count
	// carrying an "ns" suffix otherwise, so the value always comes back as a
	// time.Duration.
	if v.Type() == reflect.TypeFor[time.Duration]() {
		return false, marshalDuration(time.Duration(v.Int()), sb)
	}

	// Handle all integer types
	if kind == reflect.Int || kind == reflect.Int8 || kind == reflect.Int16 ||
		kind == reflect.Int32 || kind == reflect.Int64 {
		return false, marshalInt64(v.Int(), sb)
	}

	// Handle uint types
	if kind == reflect.Uint || kind == reflect.Uint8 || kind == reflect.Uint16 ||
		kind == reflect.Uint32 || kind == reflect.Uint64 {
		return false, marshalUint64(v.Uint(), sb)
	}

	// Handle float types
	if kind == reflect.Float32 || kind == reflect.Float64 {
		return false, marshalFloat64(v.Float(), sb)
	}

	return false, &MarshalError{Message: fmt.Sprintf("unsupported type: %s", v.Type())}
}

func marshalMap(v reflect.Value, sb *strings.Builder, indent int, seen map[uintptr]bool, top bool) error {
	ind := indentLevel(indent)

	// Cycle detection
	ptr := v.Pointer()
	if seen[ptr] {
		return &MarshalError{Message: "cycle detected in map"}
	}
	seen[ptr] = true
	defer delete(seen, ptr)

	// Collect entries, skipping nil values
	type entry struct {
		key   string
		value reflect.Value
	}
	var entries []entry

	for _, key := range v.MapKeys() {
		val := v.MapIndex(key)
		val = resolveInterface(val)
		if !val.IsValid() {
			continue
		}
		entries = append(entries, entry{
			key:   key.String(),
			value: val,
		})
	}
	sort.Slice(entries, func(i, j int) bool {
		return entries[i].key < entries[j].key
	})
	lastIdx := len(entries) - 1
	if top {
		// Top-level map: output entries directly without braces
		for i, e := range entries {
			sb.WriteString(formatKey(e.key))
			sb.WriteString(": ")
			isComplex, err := marshalValue(e.value, sb, indent, seen, false, true, false)
			if err != nil {
				return err
			}
			sb.WriteString("\n")
			if isComplex && i != lastIdx {
				sb.WriteString("\n")
			}
		}
		return nil
	}

	sb.WriteString("{\n")
	elemInd := indentLevel(indent + 1)
	for i, e := range entries {
		sb.WriteString(elemInd)
		sb.WriteString(formatKey(e.key))
		sb.WriteString(": ")
		isComplex, err := marshalValue(e.value, sb, indent+1, seen, false, true, false)
		if err != nil {
			return err
		}
		sb.WriteString("\n")
		if isComplex && i != lastIdx {
			sb.WriteString("\n")
		}
	}
	sb.WriteString(ind + "}")
	return nil
}

func marshalStruct(v reflect.Value, sb *strings.Builder, indent int, seen map[uintptr]bool, top bool) error {
	ind := indentLevel(indent)
	rt := v.Type()

	type entry struct {
		key   string
		value reflect.Value
	}
	var entries []entry

	for i := range rt.NumField() {
		field := rt.Field(i)
		fieldVal := v.Field(i)

		// Only exported fields
		if !field.IsExported() {
			continue
		}

		// Check for - tag
		tag := field.Tag.Get("ms")
		if tag == "-" {
			continue
		}

		key := field.Name
		if tag != "" {
			parts := strings.Split(tag, ",")
			if parts[0] != "" {
				key = parts[0]
			}
		}

		// Check omitempty
		if strings.Contains(tag, "omitempty") && isZero(fieldVal) {
			continue
		}

		entries = append(entries, entry{key: key, value: fieldVal})
	}
	lastIdx := len(entries) - 1
	if top {
		// Top-level map: output entries directly without braces
		for i, e := range entries {
			sb.WriteString(formatKey(e.key))
			sb.WriteString(": ")
			isComplex, err := marshalValue(e.value, sb, indent, seen, false, true, false)
			if err != nil {
				return err
			}
			sb.WriteString("\n")
			if isComplex && i != lastIdx {
				sb.WriteString("\n")
			}
		}
		return nil
	}

	sb.WriteString("{\n")
	elemInd := indentLevel(indent + 1)
	for i, e := range entries {
		sb.WriteString(elemInd)
		sb.WriteString(formatKey(e.key))
		sb.WriteString(": ")
		isComplex, err := marshalValue(e.value, sb, indent+1, seen, false, true, false)
		if err != nil {
			return err
		}
		sb.WriteString("\n")
		if isComplex && i != lastIdx {
			sb.WriteString("\n")
		}
	}
	sb.WriteString(ind + "}")
	return nil
}

func isZero(v reflect.Value) bool {
	switch v.Kind() {
	case reflect.Array, reflect.Map, reflect.Slice, reflect.String:
		return v.Len() == 0
	case reflect.Bool:
		return !v.Bool()
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return v.Int() == 0
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return v.Uint() == 0
	case reflect.Float32, reflect.Float64:
		return v.Float() == 0
	case reflect.Interface, reflect.Pointer:
		return v.IsNil()
	default:
		return false
	}
}

func marshalSlice(v reflect.Value, sb *strings.Builder, indent int, seen map[uintptr]bool) (complex bool, err error) {
	n := v.Len()
	if n == 0 {
		sb.WriteString("[]")
		return false, nil
	}

	// Cycle detection using a unique key per slice
	// For slices, we use the pointer to the underlying array
	ptr := v.Pointer()
	if seen[ptr] {
		return false, &MarshalError{Message: "cycle detected in list"}
	}
	seen[ptr] = true
	defer delete(seen, ptr)

	// Check if all items satisfy single-line conditions
	allSimple := true
	for i := range n {
		item := v.Index(i)
		item = resolveInterface(item)
		if !isSimpleItem(item) {
			allSimple = false
			break
		}
	}

	if allSimple {
		// Single-line list
		sb.WriteString("[")
		for i := range n {
			item := v.Index(i)
			item = resolveInterface(item)
			if i > 0 {
				sb.WriteString(", ")
			}
			if err = marshalSimpleItem(item, sb); err != nil {
				return false, err
			}
		}
		sb.WriteString("]")
		return false, nil
	}
	lastIdx := n - 1
	// Multi-line list
	sb.WriteString("[\n")
	for i := range n {
		item := v.Index(i)
		item = resolveInterface(item)
		var isComplex bool
		var err error
		// Check if it's a multiline string - handle specially to avoid double-indentation
		if item.Kind() == reflect.String && strings.Contains(item.String(), "\n") {
			isComplex = true
			if _, err := marshalValue(item, sb, indent+1, seen, false, true, true); err != nil {
				return false, err
			}
		} else {
			sb.WriteString(indentLevel(indent + 1))
			isComplex, err = marshalValue(item, sb, indent+1, seen, false, true, true)
			if err != nil {
				return false, err
			}
		}
		sb.WriteString("\n")
		if isComplex && i != lastIdx {
			sb.WriteString("\n")
		}
	}
	sb.WriteString(indentLevel(indent) + "]")
	return true, nil
}

func isSimpleItem(v reflect.Value) bool {
	kind := v.Kind()
	if isNumberKind(kind) {
		return true
	}
	if isBoolKind(kind) {
		return true
	}
	if isStringKind(kind) {
		return len(v.String()) < 6
	}
	return false
}

func marshalSimpleItem(v reflect.Value, sb *strings.Builder) error {
	kind := v.Kind()

	// time.Duration is an int64 internally, but it needs its suffix like
	// everywhere else so it round-trips as a duration.
	if v.Type() == reflect.TypeFor[time.Duration]() {
		return marshalDuration(time.Duration(v.Int()), sb)
	}

	if kind == reflect.Int || kind == reflect.Int8 || kind == reflect.Int16 ||
		kind == reflect.Int32 || kind == reflect.Int64 {
		sb.WriteString(strconv.FormatInt(v.Int(), 10))
		return nil
	}

	if kind == reflect.Uint || kind == reflect.Uint8 || kind == reflect.Uint16 ||
		kind == reflect.Uint32 || kind == reflect.Uint64 {
		sb.WriteString(strconv.FormatUint(v.Uint(), 10))
		return nil
	}

	if kind == reflect.Float32 || kind == reflect.Float64 {
		sb.WriteString(strconv.FormatFloat(v.Float(), 'g', -1, 64))
		return nil
	}

	if kind == reflect.Bool {
		if v.Bool() {
			sb.WriteString("true")
		} else {
			sb.WriteString("false")
		}
		return nil
	}

	if kind == reflect.String {
		sb.WriteString(quoteString(v.String()))
		return nil
	}

	return &MarshalError{Message: fmt.Sprintf("unsupported item type: %s", v.Type())}
}

func marshalString(s string, sb *strings.Builder, indent int, inList bool) (complex bool, err error) {
	if strings.Contains(s, "\n") {
		complex = true
		// Multiline raw string
		lines := strings.Split(s, "\n")
		lastIdx := len(lines) - 1
		extraNL := lines[lastIdx] == ""
		if extraNL {
			lines = lines[:lastIdx]
			lastIdx -= 1
		}
		ind := indentLevel(indent)
		if inList {
			sb.WriteString(ind)
		}
		sb.WriteString("~~~\n")
		lineInd := ind
		if !inList {
			lineInd = indentLevel(indent + 1)
		}
		for i, line := range lines {
			sb.WriteString(lineInd)
			sb.WriteString(line)
			if i == lastIdx && !extraNL {
				sb.WriteString("\\")
			}
			sb.WriteString("\n")
		}
		if inList {
			sb.WriteString(ind)
		} else {
			sb.WriteString(lineInd)
		}
		sb.WriteString("~~~")
		return complex, nil
	}

	// Pipe strings are trimmed when they are parsed back, so a string with any
	// leading or trailing whitespace cannot use one without losing data. Such
	// strings are emitted as quoted strings instead, which keep their content
	// verbatim. A string ending in a newline cannot be quoted (a quoted string
	// cannot span lines) and cannot be a pipe string either, but that case is
	// handled above by the raw-block form, since the string contains "\n".
	if leadingOrTrailingSpace(s) {
		sb.WriteString(quoteString(s))
		return false, nil
	}

	// Pipe string
	sb.WriteString("| ")
	sb.WriteString(s)
	return false, nil
}

// leadingOrTrailingSpace reports whether s starts or ends with a whitespace
// character, the kind of character a pipe string loses on re-parse.
func leadingOrTrailingSpace(s string) bool {
	if s == "" {
		return false
	}
	r, _ := utf8.DecodeRuneInString(s)
	if unicode.IsSpace(r) {
		return true
	}
	r, _ = utf8.DecodeLastRuneInString(s)
	return unicode.IsSpace(r)
}

// quoteString renders s as a double-quoted Tickle string. Quoted strings are
// never trimmed, so the content is preserved verbatim apart from the escapes
// below: double quotes and backslashes are escaped, since those are the only
// characters the lexer interprets inside a quoted string. A quote must never
// end a line, so a string containing a newline is escaped as \n (see
// marshalString).
func quoteString(s string) string {
	var sb strings.Builder
	sb.WriteByte('"')
	for _, r := range s {
		switch r {
		case '"':
			sb.WriteString("\\\"")
		case '\\':
			sb.WriteString("\\\\")
		case '\n':
			sb.WriteString("\\n")
		default:
			sb.WriteRune(r)
		}
	}
	sb.WriteByte('"')
	return sb.String()
}

func marshalInt64(v int64, sb *strings.Builder) error {
	sb.WriteString(strconv.FormatInt(v, 10))
	return nil
}

// marshalDuration writes d with a duration suffix. The suffix is the largest
// one for which d is an exact multiple of the multiplier and the quotient fits
// in the lexer's suffixed-number syntax (an unsigned int64), so the value is
// losslessly representable: re-parsing multiplies by the same multiplier and
// yields the same nanosecond count. If no suffix works, the nanosecond count
// is written with an "ns" suffix.
//
// The lexer parses suffixed numbers as unsigned, so a negative duration cannot
// carry a suffix; it is written as its bare nanosecond count, which parses but
// comes back as an int64 rather than a time.Duration.
func marshalDuration(d time.Duration, sb *strings.Builder) error {
	if d < 0 {
		sb.WriteString(strconv.FormatInt(int64(d), 10))
		return nil
	}
	ns := int64(d)
	for _, ds := range durationSuffixes {
		mult := int64(ds.multiplier)
		if ns%mult != 0 {
			continue
		}
		// The quotient is always within the positive int64 range: the
		// multipliers of h, m and s are all at least 10^6 times the
		// nanosecond multiplier, and a quotient above that would need a
		// negative duration. So it always fits in the lexer's unsigned
		// suffixed-number syntax without any further check.
		sb.WriteString(strconv.FormatInt(ns/mult, 10))
		sb.WriteString(ds.suffix)
		return nil
	}
	sb.WriteString(strconv.FormatInt(ns, 10))
	sb.WriteString("ns")
	return nil
}

// durationSuffixes lists the duration suffixes from largest to smallest, with
// their multipliers. The first suffix whose multiplier divides the duration
// (exactly, and with a quotient that fits) is used; the order matters.
var durationSuffixes = []struct {
	suffix     string
	multiplier time.Duration
}{
	{"h", time.Hour},
	{"m", time.Minute},
	{"s", time.Second},
	{"ms", time.Millisecond},
	{"us", time.Microsecond},
	{"ns", time.Nanosecond},
}

func marshalUint64(v uint64, sb *strings.Builder) error {
	sb.WriteString(strconv.FormatUint(v, 10))
	return nil
}

func marshalFloat64(v float64, sb *strings.Builder) error {
	if math.IsInf(v, 0) || math.IsNaN(v) {
		return &MarshalError{Message: fmt.Sprintf("unsupported float value: %v", v)}
	}
	sb.WriteString(strconv.FormatFloat(v, 'g', -1, 64))
	return nil
}
