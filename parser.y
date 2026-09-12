%{
package tickle

import (
	"errors"
	"fmt"
	"time"
)

%}

%union {
	str        string
	int64Val   int64
	uint64Val  uint64
	float64Val float64
	boolVal    bool
	durationVal time.Duration
	val        *value
	mapVal     *Map
	listVal    *List
	entry      *MapEntry
	entries    []*MapEntry
	values     []*value
	dottedKey  *DottedKey
	keyParts   []string
	loc        Location
	fmtloc     formatToken
}

// Tokens
%token <str>        STRING IDENT PLACEHOLDER DEFAULT_NAME
%token <fmtloc>     FORMAT
%token <int64Val>   INT64
%token <uint64Val>  UINT64
%token <float64Val> FLOAT64
%token <boolVal>    BOOL
%token <durationVal> DURATION

// Literal tokens
%token COLON COMMA LBRACE RBRACE LBRACKET RBRACKET DOT EQUALS

// Types for non-terminals
%type <mapVal>    config map_contents
%type <val>       value default_value
%type <listVal>   list_contents
%type <entries>   statements
%type <entry>     statement key_value_pair key_value_format
%type <values>    list_items
%type <dottedKey> dotted_key
%type <keyParts>  key_parts
%type <str>       key

%%

config:
	statements
	{
		yylex.(*Lexer).result = yylex.(*Lexer).root
		$$ = yylex.(*Lexer).root
	}
	|
	{
		yylex.(*Lexer).result = yylex.(*Lexer).root
		$$ = yylex.(*Lexer).root
	}
	;

statements:
	statement
	{
		$$ = []*MapEntry{$1}
	}
	| statements statement
	{
		$$ = append($1, $2)
	}
	| statements COMMA statement
	{
		$$ = append($1, $3)
	}
	;

statement:
	key_value_pair
	{
		if err := setDottedKey(yylex.(*Lexer).root, $1.Key, $1.value, $1.location); err != nil {
			yylex.Error(err.Error())
			return 1
		}
		$$ = $1
	}
	| key_value_format
	{
		$$ = &MapEntry{location: yylex.(*Lexer).location()}
	}
	| placeholder_default
	{
		$$ = &MapEntry{location: yylex.(*Lexer).location()}
	}
	;

// key_value_format is an entry whose value is a format string. The entry is
// reserved in the tree immediately but rendered only after the whole file has
// been parsed, so that default placeholder values defined further down are
// visible to it.
key_value_format:
	dotted_key COLON FORMAT
	{
		slot := yylex.(*Lexer).registerFormat($3.fs, $3.loc)
		if err := setDottedKeyDeferred(yylex.(*Lexer).root, $1, slot); err != nil {
			yylex.Error(err.Error())
			return 1
		}
		$$ = &MapEntry{location: yylex.(*Lexer).location()}
	}
	;

// key_value_pair is a single entry. A nil value marks an entry whose placeholder
// could not be resolved and which must therefore be dropped.
key_value_pair:
	dotted_key COLON value
	{
		$$ = &MapEntry{
			Key:      joinDottedKey($1),
			value:    $3,
			location: $1.Location,
		}
	}
	;

placeholder_default:
	DEFAULT_NAME EQUALS default_value
	{
		lexer := yylex.(*Lexer)
		if lexer.defaults == nil {
			lexer.defaults = make(map[string]*value)
		}
		if _, exists := lexer.defaults[$1]; exists {
			yylex.Error(fmt.Sprintf("duplicate placeholder definition: %q", $1))
			return 1
		}
		lexer.defaults[$1] = $3
	}
	;

// default_value is the right hand side of a placeholder default definition. A
// format string is not accepted there: defaults are consumed eagerly by later
// placeholders whereas a format string is rendered at the end of parsing.
default_value:
	value
	;

dotted_key:
	key_parts
	{
		$$ = &DottedKey{
			Parts:    $1,
			Location: yylex.(*Lexer).location(),
		}
	}
	;

key_parts:
	key
	{
		$$ = []string{$1}
	}
	| key_parts DOT key
	{
		$$ = append($1, $3)
	}
	;

key:
	IDENT
	{
		$$ = $1
	}
	| STRING
	{
		$$ = $1
	}
	| BOOL
	{
		if $1 {
			$$ = "true"
		} else {
			$$ = "false"
		}
	}
	;

value:
	STRING
	{
		$$ = newStringValue($1, yylex.(*Lexer).location())
	}
	| INT64
	{
		$$ = newInt64Value($1, yylex.(*Lexer).location())
	}
	| UINT64
	{
		$$ = newUint64Value($1, yylex.(*Lexer).location())
	}
	| FLOAT64
	{
		$$ = newFloat64Value($1, yylex.(*Lexer).location())
	}
	| BOOL
	{
		$$ = newBoolValue($1, yylex.(*Lexer).location())
	}
	| DURATION
	{
		$$ = newDurationValue($1, yylex.(*Lexer).location())
	}
	| PLACEHOLDER
	{
		lexer := yylex.(*Lexer)
		v, err := lexer.resolvePlaceholder($1)
		if err != nil {
			yylex.Error(err.Error())
			return 1
		}
		$$ = v
	}
	| FORMAT
	{
		$$ = yylex.(*Lexer).registerFormat($1.fs, $1.loc)
	}
	| LBRACE map_contents RBRACE
	{
		$$ = newMapValue($2, yylex.(*Lexer).location())
	}
	| LBRACE RBRACE
	{
		$$ = newMapValue(newMap(), yylex.(*Lexer).location())
	}
	| LBRACKET list_contents RBRACKET
	{
		$$ = newListValue($2, yylex.(*Lexer).location())
	}
	| LBRACKET RBRACKET
	{
		$$ = newListValue(newList(), yylex.(*Lexer).location())
	}
	;

map_contents:
	key_value_pair
	{
		m := newMap()
		if err := setDottedKey(m, $1.Key, $1.value, $1.location); err != nil {
			yylex.Error(err.Error())
			return 1
		}
		$$ = m
	}
	| map_contents key_value_pair
	{
		if err := setDottedKey($1, $2.Key, $2.value, $2.location); err != nil {
			yylex.Error(err.Error())
			return 1
		}
		$$ = $1
	}
	| map_contents COMMA key_value_pair
	{
		if err := setDottedKey($1, $3.Key, $3.value, $3.location); err != nil {
			yylex.Error(err.Error())
			return 1
		}
		$$ = $1
	}
	;

// map_format is no longer needed since value includes FORMAT directly.
// Map literals with format entries are handled by map_contents via key_value_pair.
// The setDottedKey function detects pending format values and calls setDottedKeyDeferred.

// map_entries is no longer needed.

// inline_format is no longer needed since format entries are handled by key_value_pair.

list_contents:
	list_items
	{
		l := newList()
		for _, item := range $1 {
			l.append(item)
		}
		registerListItems(l, $1)
		$$ = l
	}
	;

list_items:
	value
	{
		$$ = []*value{$1}
	}
	| list_items value
	{
		$$ = append($1, $2)
	}
	| list_items COMMA value
	{
		$$ = append($1, $3)
	}
	;

%%

// joinDottedKey joins dotted key parts with dots
func joinDottedKey(dk *DottedKey) string {
	if len(dk.Parts) == 1 {
		return dk.Parts[0]
	}
	result := dk.Parts[0]
	for i := 1; i < len(dk.Parts); i++ {
		result += "." + dk.Parts[i]
	}
	return result
}

// registerListItems associates each pending format value in a freshly built list
// with the list that contains it, so that the renderer can replace or drop the
// item in place.
func registerListItems(list *List, items []*value) {
	for i, item := range items {
		if !item.pending() {
			continue
		}
		index := i
		item.replace = func(text string, dropped bool) {
			if dropped {
				list.markRemoved(index)
				return
			}
			item.render(text)
		}
	}
}

// setDottedKey sets a value at a dotted key path in a map. A nil value comes
// from a placeholder whose name could not be resolved: such an entry is dropped
// from its enclosing map, so nothing is stored. A pending format value is
// reserved through setDottedKeyDeferred, which fills it in once the whole file
// has been read.
func setDottedKey(m *Map, key string, v *value, loc Location) error {
	if v == nil {
		return nil
	}
	parts := splitDottedKey(key)
	if v.pending() {
		return setDottedKeyDeferred(m, &DottedKey{Parts: parts, Location: loc}, v)
	}

	if len(parts) == 1 {
		// Simple key
		if m.has(key) {
			existing, _ := m.get(key)
			if existing.typ != v.typ {
				return &TypeError{Key: key, Location: loc}
			}
			// For maps, we need to merge
			if v.typ == typeMap {
				return mergeMap(existing.m, v.m, loc)
			}
			return &DuplicateKeyError{Key: key, Location: loc}
		}
		m.index[key] = len(m.Entries)
		m.Entries = append(m.Entries, &MapEntry{Key: key, value: v, location: loc})
		return nil
	}

	// Dotted key - need to create/navigate nested maps
	current := m
	for i := 0; i < len(parts)-1; i++ {
		part := parts[i]
		if current.has(part) {
			existing, _ := current.get(part)
			if existing.typ != typeMap {
				return &TypeError{Key: part, Location: loc}
			}
			current = existing.m
		} else {
			// Create new nested map
			nested := newMap()
			newVal := newMapValue(nested, loc)
			current.index[part] = len(current.Entries)
			current.Entries = append(current.Entries, &MapEntry{Key: part, value: newVal, location: loc})
			current = nested
		}
	}

	// Set the final key
	finalKey := parts[len(parts)-1]
	if current.has(finalKey) {
		existing, _ := current.get(finalKey)
		if existing.typ != v.typ {
			return &TypeError{Key: finalKey, Location: loc}
		}
		if v.typ == typeMap {
			return mergeMap(existing.m, v.m, loc)
		}
		return &DuplicateKeyError{Key: key, Location: loc}
	}
	current.index[finalKey] = len(current.Entries)
	current.Entries = append(current.Entries, &MapEntry{Key: finalKey, value: v, location: loc})
	return nil
}

// setDottedKeyDeferred reserves an entry for a format string at the given dotted
// key path and wires up the callback through which the renderer installs the
// resolved text, or removes the entry when a placeholder has no value. root is
// the map that owns the top level of the path.
func setDottedKeyDeferred(root *Map, dk *DottedKey, slot *value) error {
	parts := dk.Parts
	loc := slot.location

	current := root
	for i := 0; i < len(parts)-1; i++ {
		part := parts[i]
		if current.has(part) {
			existing, _ := current.get(part)
			if existing.typ != typeMap {
				return &TypeError{Key: part, Location: loc}
			}
			current = existing.m
		} else {
			nested := newMap()
			newVal := newMapValue(nested, loc)
			current.index[part] = len(current.Entries)
			current.Entries = append(current.Entries, &MapEntry{Key: part, value: newVal, location: loc})
			current = nested
		}
	}

	name := parts[len(parts)-1]
	if entry, ok := current.entry(name); ok {
		if !entry.value.pending() && entry.value.typ != typeMap {
			return &DuplicateKeyError{Key: name, Location: loc}
		}
		// Overwrite the reserved entry so that only this format string renders here.
		entry.value = slot
	} else {
		current.index[name] = len(current.Entries)
		current.Entries = append(current.Entries, &MapEntry{Key: name, value: slot, location: loc})
	}

	slot.replace = func(text string, dropped bool) {
		if dropped {
			current.removeKeys(map[string]bool{name: true})
			return
		}
		slot.render(text)
	}
	slot.rootKeys = append(slot.rootKeys, parts[0])
	return nil
}

// splitDottedKey splits a dotted key into parts
func splitDottedKey(key string) []string {
	var parts []string
	var current string
	for _, r := range key {
		if r == '.' {
			if current != "" {
				parts = append(parts, current)
				current = ""
			}
		} else {
			current += string(r)
		}
	}
	if current != "" {
		parts = append(parts, current)
	}
	return parts
}

// mergeMap merges source map into destination map. An entry holding an
// unrendered format value adopts the incoming value; conversely a format value
// in the source replaces whatever the destination holds.
func mergeMap(dst, src *Map, loc Location) error {
	for _, entry := range src.Entries {
		if dstEntry, ok := dst.entry(entry.Key); ok {
			if dstEntry.value.pending() || entry.value.pending() {
				dstEntry.value = entry.value
				continue
			}
			if dstEntry.value.typ != entry.value.typ {
				return &TypeError{Key: entry.Key, Location: loc}
			}
			if entry.value.typ == typeMap {
				if err := mergeMap(dstEntry.value.m, entry.value.m, loc); err != nil {
					return err
				}
			} else {
				return &DuplicateKeyError{Key: entry.Key, Location: loc}
			}
		} else {
			dst.index[entry.Key] = len(dst.Entries)
			dst.Entries = append(dst.Entries, entry)
		}
	}
	return nil
}

// parseFile runs the parser over input and returns the lexer holding the result
// tree, with every format string rendered.
func parseFile(input []byte, resolver Resolver) (*Lexer, error) {
	lexer := NewLexer(string(input))
	lexer.resolver = resolver
	yyParse(lexer)
	if lexer.err != nil {
		return nil, lexer.err
	}
	if err := lexer.renderFormats(); err != nil {
		return nil, err
	}
	return lexer, nil
}

// Parse parses Tickle configuration from input bytes into the given output map.
// The output map must not be nil. Any placeholder - including one embedded in a
// format string - makes Parse return an error, because no resolver is available.
// Use ParseWithResolver to substitute placeholder values while parsing.
func Parse(input []byte, output map[string]any) error {
	if output == nil {
		return errors.New("tickle: output map must not be nil")
	}
	lexer, err := parseFile(input, nil)
	if err != nil {
		return err
	}
	for _, entry := range lexer.result.Entries {
		if entry.value != nil {
			output[entry.Key] = entry.value.toNative()
		}
	}
	return nil
}

// ParseWithResolver parses Tickle configuration from input bytes into the given
// output map, resolving any placeholders using the provided resolver. The output
// map must not be nil. Placeholders that the resolver does not provide a value
// for are removed together with the entry or list item that contains them,
// unless the file defines a default value for them.
func ParseWithResolver(input []byte, output map[string]any, resolver Resolver) error {
	if output == nil {
		return errors.New("tickle: output map must not be nil")
	}
	lexer, err := parseFile(input, resolver)
	if err != nil {
		return err
	}
	for _, entry := range lexer.result.Entries {
		if entry.value != nil {
			output[entry.Key] = entry.value.toNative()
		}
	}
	return nil
}

// yyError is called by the parser when there's an error
func (l *Lexer) Error(s string) {
	l.err = &ParseError{
		Message:  fmt.Sprintf("parse error at line %d, column %d: %s", l.line, l.col, s),
		Location: l.location(),
	}
}
