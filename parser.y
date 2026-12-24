%{
package tkl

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
	keyEntry   *keyEntry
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
%type <entry>     statement
%type <keyEntry>  key_value_pair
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
		// The entry is already stored in the root map, so the statement itself
		// carries no value; like the other alternatives it yields a placeholder.
		if err := setKeyPath(yylex.(*Lexer).root, $1.parts, $1.value, $1.location); err != nil {
			yylex.Error(err.Error())
			return 1
		}
		$$ = &MapEntry{location: $1.location}
	}
	| placeholder_default
	{
		$$ = &MapEntry{location: yylex.(*Lexer).location()}
	}
	;

// key_value_pair is a single entry. A nil value marks an entry whose placeholder
// could not be resolved and which must therefore be dropped.
//
// The parts of the key are carried along rather than flattened into a single
// string: a quoted part is a key of its own, so a dot inside it must not be
// mistaken for a nesting separator. Flattening and re-splitting would lose that
// distinction and would make the meaning of "a.b" depend on the quotes.
key_value_pair:
	dotted_key COLON value
	{
		$$ = &keyEntry{
			parts:    $1.Parts,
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
		// A format string is rejected as a default value: it is rendered once the
		// whole file has been parsed, which is after every placeholder - including
		// the ones this default would feed - has already consumed it, so there is
		// no rendering order that could make it work.
		//
		// A placeholder default is fine: `x = $(y)` names another placeholder,
		// and the chain is followed when the default is looked up.
		if $3 != nil && $3.typ == typeFormat && !$3.rendered {
			yylex.Error(fmt.Sprintf("placeholder default %q cannot be a format string", $1))
			return 1
		}
		// A default value that is itself a placeholder is stored detached from
		// the use site it was read as. A placeholder in a value position is
		// registered as a use site, carrying the place in the tree - and so the
		// callback that installs its result - of the entry it was written in,
		// which a definition does not have. Storing that value would both
		// register a use that was never written and let the definition and the
		// use resolve into each other.
		stored := $3
		if stored.pendingPlaceholder() {
			// Drop the registration of the use site this value was read as.
			if last := len(lexer.pendingPlaceholders) - 1; last >= 0 && lexer.pendingPlaceholders[last] == stored {
				lexer.pendingPlaceholders = lexer.pendingPlaceholders[:last]
			}
			stored = &value{typ: typePlaceholder, name: stored.name, location: stored.location}
		}
		lexer.defaults[$1] = stored
	}
	;

// default_value is the right hand side of a placeholder default definition.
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

// A bare key is an IDENT or a STRING only. "true" and "false" lex as BOOL
// wherever they appear, so accepting BOOL here would make them keys while
// they are documented to be boolean values; to use the word as a key it has
// to be quoted ("true": 1).
key:
	IDENT
	{
		$$ = $1
	}
	| STRING
	{
		$$ = $1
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
		// The placeholder is resolved once the whole file has been parsed, so a
		// default value defined further down is visible to it.
		$$ = yylex.(*Lexer).registerPlaceholder($1, yylex.(*Lexer).location())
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
		if err := setKeyPath(m, $1.parts, $1.value, $1.location); err != nil {
			yylex.Error(err.Error())
			return 1
		}
		$$ = m
	}
	| map_contents key_value_pair
	{
		if err := setKeyPath($1, $2.parts, $2.value, $2.location); err != nil {
			yylex.Error(err.Error())
			return 1
		}
		$$ = $1
	}
	| map_contents COMMA key_value_pair
	{
		if err := setKeyPath($1, $3.parts, $3.value, $3.location); err != nil {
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

// keyEntry is a key-value pair awaiting storage, together with the parts of its
// key as the grammar saw them. The parts are kept separate rather than joined
// into one string: a quoted part such as "a.b" is a single key, and joining then
// re-splitting would turn its dot into a nesting separator.
type keyEntry struct {
	parts    []string
	value    *value
	location Location
}

// setKeyPath stores v inside m under the given key path. The path comes straight
// from the grammar, so its parts are exactly the keys written in the source:
// unquoted parts are nested by the dots between them, while a quoted part is one
// key and keeps its dots.
//
// A nil value comes from a placeholder whose name could not be resolved: such an
// entry is dropped from its enclosing map, so nothing is stored.
func setKeyPath(m *Map, parts []string, v *value, loc Location) error {
	if v == nil {
		return nil
	}
	if err := validateKeyParts(parts, loc); err != nil {
		return err
	}
	return setValueAt(m, parts, v, loc)
}

// validateKeyParts reports an empty key part, which has no representation in the
// output map. It cannot happen for bare keys, since a bare key is at least one
// character long, but a quoted key may be written as "".
func validateKeyParts(parts []string, loc Location) error {
	for _, part := range parts {
		if part == "" {
			return &ParseError{
				Message:  "empty key",
				Location: loc,
			}
		}
	}
	return nil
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
		item.replace = func(resolved *value, dropped bool) {
			if dropped {
				list.markRemoved(index)
				return
			}
			if item.pendingPlaceholder() {
				item.resolve(resolved)
				return
			}
			item.render(resolved.str)
		}
	}
}



// setValueAt sets a value at a key path inside m. The intermediate maps of the
// path are created when they do not exist yet. The last part of the path
// addresses a leaf, which is merged into when both the existing and the incoming
// value are maps, and reported as a duplicate key otherwise: a leaf key is never
// silently overwritten, whatever kind of value it holds.
//
// A pending value is wired up through bindSlot, which is how the resolver finds
// the place to put the resolved value once the whole file has been read.
func setValueAt(m *Map, parts []string, v *value, loc Location) error {
	current := m
	for _, part := range parts[:len(parts)-1] {
		existing, ok := current.get(part)
		if !ok {
			nested := newMap()
			current.set(part, newMapValue(nested, loc), loc)
			current = nested
			continue
		}
		if existing.typ != typeMap {
			return &TypeError{Key: part, Location: loc}
		}
		current = existing.m
	}

	leaf := parts[len(parts)-1]
	existing, ok := current.get(leaf)
	if !ok {
		current.set(leaf, v, loc)
		if v.pending() {
			bindSlot(current, leaf, v)
		}
		return nil
	}

	if existing.typ == typeMap && v.typ == typeMap {
		return mergeMap(existing.m, v.m, loc)
	}
	if !clash(existing, v) {
		// Both sides hold values that can end up being the same kind of value,
		// so the key is specified more than once. A format string counts as the
		// string it renders to, which is what makes this a duplicate key rather
		// than a type error.
		return &DuplicateKeyError{Key: leaf, Location: loc}
	}
	return &TypeError{Key: leaf, Location: loc}
}

// clash reports whether the two values held by the same key are of genuinely
// different kinds, as opposed to merely being written differently.
//
// A pending value stands in for a value that is not known yet, so it is judged
// by the kind of value it will end up holding rather than by the kind of token
// it was written as. A format string always renders to a string, so it clashes
// with a map or a list but not with any scalar. A placeholder may resolve to
// anything, so it is judged the same way: a container is a kind it can never
// become by being substituted, while any scalar is one it might become.
func clash(a, b *value) bool {
	if a.pending() || b.pending() {
		return a.typ == typeMap || b.typ == typeMap ||
			a.typ == typeList || b.typ == typeList
	}
	return a.typ != b.typ
}

// set adds (or replaces) an entry under key, keeping the index in sync.
func (m *Map) set(key string, v *value, loc Location) {
	if idx, ok := m.index[key]; ok {
		m.Entries[idx].value = v
		return
	}
	m.index[key] = len(m.Entries)
	m.Entries = append(m.Entries, &MapEntry{Key: key, value: v, location: loc})
}

// bindSlot remembers the map m and the key it was just stored under, so that the
// resolver knows where the resolved value of the pending value v belongs - and
// which entry to remove when a placeholder has no value.
func bindSlot(m *Map, key string, v *value) {
	v.owner = m
	v.ownerKey = key
	v.replace = func(resolved *value, dropped bool) {
		if dropped {
			v.owner.remove(v.ownerKey)
			return
		}
		if v.pendingPlaceholder() {
			v.resolve(resolved)
			return
		}
		v.render(resolved.str)
	}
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

// mergeMap merges source into destination, both of which are the maps held by
// the same key of their enclosing map. Every entry of source is stored at its
// own key path, so that a key of source differing from one of destination only
// in its nested parts extends the value already there instead of clashing with
// it:
//
//	{x: 1} followed by {x: f|a} is a duplicate key, because x is a leaf in both
//	maps, whereas {y: 1} followed by {z: f|a} yields {y: 1, z: "a"}.
func mergeMap(dst, src *Map, loc Location) error {
	for _, entry := range src.Entries {
		existing, ok := dst.get(entry.Key)
		if !ok {
			if err := setValueAt(dst, splitDottedKey(entry.Key), entry.value, entry.location); err != nil {
				return err
			}
			continue
		}
		if existing.typ == typeMap && entry.value.typ == typeMap {
			if err := mergeMap(existing.m, entry.value.m, loc); err != nil {
				return err
			}
			continue
		}
		if clash(existing, entry.value) {
			return &TypeError{Key: entry.Key, Location: loc}
		}
		// Both sides hold values that can end up being the same kind, so the
		// key is specified more than once.
		return &DuplicateKeyError{Key: entry.Key, Location: loc}
	}
	return nil
}

// parseFile runs the parser over input and returns the lexer holding the result
// tree, with every format string rendered.
func parseFile(input []byte, resolver Resolver, stringResolver StringResolver) (*Lexer, error) {
	lexer := NewLexer(string(input))
	lexer.resolver = resolver
	lexer.stringResolver = stringResolver
	yyParse(lexer)
	if lexer.err != nil {
		return nil, lexer.err
	}
	if err := lexer.renderFormats(); err != nil {
		return nil, err
	}
	return lexer, nil
}

// Option is an option that customizes the behavior of Parse.
type Option func(*parseOptions)

// parseOptions holds the parsed options for a single Parse call.
type parseOptions struct {
	resolver       Resolver
	stringResolver StringResolver
}

// WithResolver returns an Option that makes Parse resolve placeholders using
// the provided resolver. Placeholders that the resolver does not provide a
// value for are removed together with the entry or list item that contains
// them, unless the file defines a default value for them.
func WithResolver(resolver Resolver) Option {
	return func(o *parseOptions) {
		o.resolver = resolver
	}
}

// WithStringResolver returns an Option that makes Parse resolve placeholders
// using the provided string resolver.
//
// The string the resolver returns is converted to the Tickle value type it
// spells - it is parsed with the same value grammar as the configuration
// itself - so "100" becomes an integer, "12h" a duration and "true" a boolean.
// The target type is derived from the placeholder's use site: the string is
// converted to the type it spells on its own, and text that is not a valid
// Tickle literal - a bare word, for instance - is the string it stands for.
// The string resolver is only supported for primitive types: a string that
// would convert to a map or a list is an error.
//
// Like WithResolver, placeholders that the resolver does not provide a value
// for are removed together with the entry or list item that contains them,
// unless the file defines a default value for them.
func WithStringResolver(resolver StringResolver) Option {
	return func(o *parseOptions) {
		o.stringResolver = resolver
	}
}

// Parse parses Tickle configuration from input bytes into the given output map.
// The output map must not be nil. Without options, any placeholder - including
// one embedded in a format string - makes Parse return an error, because no
// resolver is available. Use WithResolver or WithStringResolver to substitute
// placeholder values while parsing.
func Parse(input []byte, output map[string]any, opts ...Option) error {
	if output == nil {
		return errors.New("tkl: output map must not be nil")
	}
	var options parseOptions
	for _, opt := range opts {
		opt(&options)
	}
	lexer, err := parseFile(input, options.resolver, options.stringResolver)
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

// yyError is called by the parser when there's an error.
//
// If the lexer already recorded an error, that error is the more specific one
// and is kept: a lexer error makes it return 0, which the parser sees as end of
// input and then reports as a generic syntax error. Overwriting it here would
// replace the precise message (e.g. "invalid hex number") with a useless one.
func (l *Lexer) Error(s string) {
	if l.err != nil {
		return
	}
	l.err = atLocation(l.location(), s)
}
