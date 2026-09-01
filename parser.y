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
}

// Tokens
%token <str>        STRING IDENT PLACEHOLDER DEFAULT_NAME
%token <int64Val>   INT64
%token <uint64Val>  UINT64
%token <float64Val> FLOAT64
%token <boolVal>    BOOL
%token <durationVal> DURATION

// Literal tokens
%token COLON COMMA LBRACE RBRACE LBRACKET RBRACKET DOT EQUALS

// Types for non-terminals
%type <mapVal>    config map_contents
%type <val>       value
%type <listVal>   list_contents
%type <entries>   statements
%type <entry>     key_value_pair statement
%type <values>    list_items
%type <dottedKey> dotted_key
%type <keyParts>  key_parts
%type <str>       key

%%

config:
	statements
	{
		m := newMap()
		for _, entry := range $1 {
			if entry.value == nil {
				continue
			}
			if err := setDottedKey(m, entry.Key, entry.value, entry.location); err != nil {
				yylex.Error(err.Error())
				return 1
			}
		}
		yylex.(*Lexer).result = m
		$$ = m
	}
	|
	{
		yylex.(*Lexer).result = newMap()
		$$ = newMap()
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
		$$ = $1
	}
	| placeholder_default
	{
		$$ = &MapEntry{Key: "", value: nil, location: yylex.(*Lexer).location()}
	}
	;

placeholder_default:
	DEFAULT_NAME EQUALS value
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

list_contents:
	list_items
	{
		l := newList()
		for _, item := range $1 {
			l.append(item)
		}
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

// setDottedKey sets a value at a dotted key path in a map
func setDottedKey(m *Map, key string, v *value, loc Location) error {
	parts := splitDottedKey(key)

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

// mergeMap merges source map into destination map
func mergeMap(dst, src *Map, loc Location) error {
	for _, entry := range src.Entries {
		if dst.has(entry.Key) {
			existing, _ := dst.get(entry.Key)
			if existing.typ != entry.value.typ {
				return &TypeError{Key: entry.Key, Location: loc}
			}
			if entry.value.typ == typeMap {
				if err := mergeMap(existing.m, entry.value.m, loc); err != nil {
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

// Parse parses Tickle configuration from input bytes into the given output map.
// The output map must not be nil.
func Parse(input []byte, output map[string]any) error {
	if output == nil {
		return errors.New("tickle: output map must not be nil")
	}
	lexer := NewLexer(string(input))
	yyParse(lexer)
	if lexer.err != nil {
		return lexer.err
	}
	for _, entry := range lexer.result.Entries {
	    if entry.value != nil {
    		output[entry.Key] = entry.value.toNative()
	    }
	}
	return nil
}

// ParseWithResolver parses Tickle configuration from input bytes into the given
// output map, resolving any placeholders using the provided resolver. The
// output map must not be nil. If a placeholder cannot be resolved (because the
// resolver is nil or does not provide a value for it), an error is returned.
func ParseWithResolver(input []byte, output map[string]any, resolver Resolver) error {
	if output == nil {
		return errors.New("tickle: output map must not be nil")
	}
	lexer := NewLexer(string(input))
	lexer.resolver = resolver
	yyParse(lexer)
	if lexer.err != nil {
		return lexer.err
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
