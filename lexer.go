package tkl

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// Lexer tokenizes Tickle configuration input
type Lexer struct {
	input               string
	pos                 int
	line                int
	col                 int
	result              *Map
	root                *Map
	err                 error
	lastTok             int
	resolver            Resolver
	stringResolver      StringResolver
	defaults            map[string]*value
	pendingFormats      []*value
	pendingPlaceholders []*value
	// resolving names the defaults whose placeholder chain is currently being
	// followed, so that a cycle is reported rather than looped over.
	resolving map[string]bool
}

// NewLexer creates a new Lexer
func NewLexer(input string) *Lexer {
	root := newMap()
	return &Lexer{
		input: input,
		pos:   0,
		line:  1,
		col:   1,
		root:  root,
	}
}

// location returns the current location
func (l *Lexer) location() Location {
	return Location{Line: l.line, Column: l.col}
}

// peek returns the current character without advancing.
// The input is decoded as UTF-8, so multi-byte characters are returned as
// single runes.
func (l *Lexer) peek() rune {
	if l.pos >= len(l.input) {
		return 0
	}
	r, _ := utf8.DecodeRuneInString(l.input[l.pos:])
	return r
}

// peekN returns the character n bytes ahead of the current position without
// advancing. Used only for ASCII lookahead (the byte offset is meaningful for
// the few bytes we look ahead).
func (l *Lexer) peekN(n int) rune {
	if l.pos+n >= len(l.input) {
		return 0
	}
	r, _ := utf8.DecodeRuneInString(l.input[l.pos+n:])
	return r
}

// advance moves to the next character and returns it. The position advances by
// the full width of the decoded rune, so multi-byte UTF-8 characters are
// consumed as a single unit.
func (l *Lexer) advance() rune {
	if l.pos >= len(l.input) {
		return 0
	}
	r, w := utf8.DecodeRuneInString(l.input[l.pos:])
	l.pos += w
	if r == '\n' {
		l.line++
		l.col = 1
	} else {
		l.col++
	}
	return r
}

// skipWhitespace skips whitespace and comments
func (l *Lexer) skipWhitespace() {
	for {
		r := l.peek()
		if r == 0 {
			return
		}
		if r == ' ' || r == '\t' || r == '\n' || r == '\r' {
			l.advance()
			continue
		}
		if r == '#' {
			// Skip comment until end of line
			for l.peek() != 0 && l.peek() != '\n' {
				l.advance()
			}
			continue
		}
		break
	}
}

// isWhitespaceOrComment reports whether the character at pos (skipping leading
// whitespace) is '='. Used for lookahead to distinguish default placeholder
// definitions from regular keys.
func (l *Lexer) nextNonSpaceIsEquals() bool {
	i := l.pos
	for i < len(l.input) {
		c := l.input[i]
		if c == ' ' || c == '\t' || c == '\r' {
			i++
			continue
		}
		if c == '\n' {
			return false
		}
		if c == '#' {
			for i < len(l.input) && l.input[i] != '\n' {
				i++
			}
			continue
		}
		return c == '='
	}
	return false
}

// Lex returns the next token
func (l *Lexer) Lex(lval *yySymType) int {
	l.skipWhitespace()

	if l.pos >= len(l.input) {
		return 0
	}

	r := l.peek()

	// Single character tokens
	switch r {
	case ':':
		l.advance()
		l.lastTok = COLON
		return COLON
	case ',':
		l.advance()
		l.lastTok = COMMA
		return COMMA
	case '{':
		l.advance()
		l.lastTok = LBRACE
		return LBRACE
	case '}':
		l.advance()
		l.lastTok = RBRACE
		return RBRACE
	case '[':
		l.advance()
		l.lastTok = LBRACKET
		return LBRACKET
	case ']':
		l.advance()
		l.lastTok = RBRACKET
		return RBRACKET
	case '.':
		l.advance()
		l.lastTok = DOT
		return DOT
	case '=':
		l.advance()
		l.lastTok = EQUALS
		return EQUALS
	case '|':
		return l.lexPipeString(lval)
	case '$':
		if l.peekN(1) == '(' {
			return l.lexPlaceholder(lval)
		}
		l.err = &ParseError{
			Message:  "unexpected character: $",
			Location: l.location(),
		}
		return 0
	}

	// String literals
	if r == '"' || r == '\'' {
		return l.lexString(lval, r)
	}

	// Raw string block
	if r == '~' && l.peekN(1) == '~' && l.peekN(2) == '~' {
		return l.lexRawString(lval)
	}

	// A sign only ever starts a number, and the previous token tells whether
	// the grammar can still accept a value here: after a colon, a comma or an
	// opening brace it can, and the sign starts a number. Anywhere else - at
	// the start of a key, or trailing a completed key-value pair - a sign
	// cannot begin a number, so it is reported as an invalid key rather than
	// as a confusing "expected number". Without this, `max-context: 1000`
	// lexed as the identifier `max`, then tried to parse `-context` as a
	// number and failed with the misleading "expected number".
	if r == '+' || r == '-' {
		switch l.lastTok {
		case COLON, COMMA, LBRACE, LBRACKET:
			return l.lexNumber(lval)
		}
		l.err = &ParseError{
			Message:  fmt.Sprintf("invalid key: %q is not a valid bare key character; a sign is only valid in front of a number", string(r)),
			Location: l.location(),
		}
		return 0
	}
	if isDigit(r) {
		return l.lexNumber(lval)
	}

	// Identifiers, keywords and default placeholder names. A bare (unquoted)
	// key is restricted to the ASCII character set, so it starts with an ASCII
	// letter or an underscore; any other character has to be quoted (see
	// isBareKeyStart).
	if isBareKeyStart(r) {
		return l.lexIdentOrFormat(lval)
	}

	l.err = &ParseError{
		Message:  fmt.Sprintf("unexpected character: %c", r),
		Location: l.location(),
	}
	return 0
}

// lexIdentOrFormat dispatches between a plain identifier and a format string. The
// ASCII letter "f" is special: when immediately followed by a string introducer
// (a quote, '|' or "~~~") it starts a format string, as in f"Greetings $(name)",
// f| api_$(key) or f~~~ ... ~~~. In every other position it behaves like any
// other identifier character, so keys such as "file" - or "f" itself - still
// parse.
func (l *Lexer) lexIdentOrFormat(lval *yySymType) int {
	if l.peek() == 'f' && l.isFormatIntroducer(1) {
		return l.lexFormatString(lval)
	}
	return l.lexIdent(lval)
}

// isFormatIntroducer reports whether the input beginning at offset bytes from the
// current position introduces a string literal (a quoted string, a pipe string or
// a raw string block), which turns a preceding "f" into a format string prefix.
func (l *Lexer) isFormatIntroducer(offset int) bool {
	r := l.peekN(offset)
	if r == '"' || r == '\'' || r == '|' {
		return true
	}
	return r == '~' && l.peekN(offset+1) == '~' && l.peekN(offset+2) == '~'
}

// lexFormatString lexes a format string: an "f" prefix followed by a quoted
// string, a pipe string or a raw string block. Placeholder references of the
// form $(NAME) inside the literal text are recognised and returned as a FORMAT
// token whose parts are stored in lval.fmt.
//
// Only the lowercase "f" is a prefix; an uppercase "F" is an ordinary letter, so
// F"..." is a syntax error and F is still a valid bare key.
func (l *Lexer) lexFormatString(lval *yySymType) int {
	startLoc := l.location()
	l.advance() // consume the f prefix

	var (
		parts []formatPart
		err   error
	)

	switch r := l.peek(); {
	case r == '"' || r == '\'':
		parts, err = l.scanQuoted(r)
	case r == '|':
		l.advance() // consume |
		parts = l.scanPipe()
	default:
		parts, err = l.scanRawBlock()
	}

	if err != nil {
		l.err = err
		return 0
	}

	if !hasPlaceholderParts(parts) {
		l.err = &ParseError{
			Message:  "format string contains no placeholder",
			Location: startLoc,
		}
		return 0
	}

	lval.fmtloc = formatToken{fs: &formatString{parts: parts}, loc: startLoc}
	l.lastTok = FORMAT
	return FORMAT
}

// hasPlaceholderParts reports whether parts contains at least one placeholder.
func hasPlaceholderParts(parts []formatPart) bool {
	for _, p := range parts {
		if p.kind == partPlaceholder {
			return true
		}
	}
	return false
}

// appendText adds literal text to parts, merging it with a preceding text part.
func appendText(parts []formatPart, text string) []formatPart {
	if text == "" {
		return parts
	}
	if n := len(parts); n > 0 && parts[n-1].kind == partText {
		parts[n-1].text += text
		return parts
	}
	return append(parts, formatPart{kind: partText, text: text})
}

// scanPlaceholder reads a "$(name)" reference starting at the current position,
// which must be '$'.
func (l *Lexer) scanPlaceholder() (string, error) {
	startLoc := l.location()
	l.advance() // consume $
	if l.peek() != '(' {
		return "", &ParseError{
			Message:  `expected "$(" in format string`,
			Location: startLoc,
		}
	}
	l.advance() // consume (

	var sb strings.Builder
	for {
		r := l.peek()
		if r == 0 || r == '\n' {
			return "", &ParseError{Message: "unterminated placeholder", Location: startLoc}
		}
		if r == ')' {
			l.advance() // consume )
			break
		}
		if !isPlaceholderChar(r) {
			return "", &ParseError{
				Message:  fmt.Sprintf("invalid placeholder name: %c", r),
				Location: l.location(),
			}
		}
		sb.WriteRune(l.advance())
	}

	if sb.Len() == 0 {
		return "", &ParseError{Message: "empty placeholder name", Location: startLoc}
	}
	return sb.String(), nil
}

// scanQuoted reads a quoted string body and splits it into format parts. The
// opening quote has NOT been consumed yet; this function consumes it first.
// Escapes are processed exactly as for plain strings; "\$(" escapes the dollar
// sign so that it is not treated as a placeholder.
func (l *Lexer) scanQuoted(quote rune) ([]formatPart, error) {
	l.advance() // consume opening quote
	var parts []formatPart
	var sb strings.Builder

	for {
		r := l.peek()
		if r == 0 {
			return nil, &ParseError{Message: "unterminated string", Location: l.location()}
		}
		if r == '\n' {
			return nil, &ParseError{
				Message:  "string cannot span multiple lines",
				Location: l.location(),
			}
		}
		if r == quote {
			l.advance() // consume closing quote
			break
		}
		if r == '$' && l.peekN(1) == '(' {
			name, err := l.scanPlaceholder()
			if err != nil {
				return nil, err
			}
			parts = appendText(parts, sb.String())
			sb.Reset()
			parts = append(parts, formatPart{kind: partPlaceholder, name: name})
			continue
		}
		if r == '\\' {
			l.advance() // consume backslash
			escaped := l.advance()
			if escaped == '$' && l.peek() == '(' {
				// \$( is an escaped placeholder introducer: emit a literal "$("
				l.advance()
				sb.WriteString("$(")
				continue
			}
			if !isEscapeRune(escaped) {
				return nil, &ParseError{
					Message:  fmt.Sprintf("invalid escape sequence: \\%c", escaped),
					Location: l.location(),
				}
			}
			sb.WriteRune(escapeRune(escaped))
			continue
		}
		sb.WriteRune(l.advance())
	}

	parts = appendText(parts, sb.String())
	return parts, nil
}

// escapeRune returns the character produced by a backslash escape. Only the
// escape sequences listed in the spec are recognised: \\n, \\t, \\r and the
// escapes of the quote characters themselves, which keep the quote. Anything
// else is not an escape; it is the caller's job to reject it. A backslash
// before any other character is an error rather than a silent drop of the
// backslash.
func escapeRune(escaped rune) rune {
	switch escaped {
	case 'n':
		return '\n'
	case 't':
		return '\t'
	case 'r':
		return '\r'
	default:
		// \\, \" and \' keep the character itself
		return escaped
	}
}

// isEscapeRune reports whether c may follow a backslash in a quoted string.
// A backslash before '$(' in a quoted format string is handled separately as
// the escaped placeholder introducer; anywhere else, and in a plain string,
// '\$' is not an escape.
func isEscapeRune(c rune) bool {
	switch c {
	case 'n', 't', 'r', '\\', '"', '\'':
		return true
	}
	return false
}

// scanPipe reads the rest of the line as a pipe-style format string. Leading
// whitespace is skipped and the result is trimmed, just like a plain pipe
// string. The '#' character does not start a comment here. A backslash before
// $( escapes the placeholder introducer and is omitted from the literal text.
func (l *Lexer) scanPipe() []formatPart {
	var parts []formatPart
	var sb strings.Builder

	for {
		r := l.peek()
		if r == 0 || r == '\n' {
			break
		}
		if r == '\\' && l.peekN(1) == '$' && l.peekN(2) == '(' {
			l.advance() // consume the backslash
			sb.WriteString("$(")
			l.advance() // consume $
			l.advance() // consume (
			continue
		}
		if r == '$' && l.peekN(1) == '(' {
			name, err := l.scanPlaceholder()
			if err != nil {
				l.err = err
				return nil
			}
			parts = appendText(parts, sb.String())
			sb.Reset()
			parts = append(parts, formatPart{kind: partPlaceholder, name: name})
			continue
		}
		sb.WriteRune(l.advance())
	}

	parts = appendText(parts, sb.String())
	return trimFormatParts(parts)
}

// trimFormatParts trims leading whitespace of the first text part and trailing
// whitespace of the last text part, mirroring how pipe strings are trimmed.
func trimFormatParts(parts []formatPart) []formatPart {
	if len(parts) == 0 {
		return parts
	}
	if parts[0].kind == partText {
		parts[0].text = strings.TrimLeft(parts[0].text, " \t\r\n")
	}
	if n := len(parts) - 1; parts[n].kind == partText {
		parts[n].text = strings.TrimRight(parts[n].text, " \t\r\n")
	}
	return parts
}

// scanRawBlock reads a raw string block (the opening "~~~" has not been consumed
// yet) and splits its content into format parts. Indentation stripping, tab
// expansion and backslash continuations behave exactly as for plain raw string
// blocks.
func (l *Lexer) scanRawBlock() ([]formatPart, error) {
	content, err := l.readRawBlock()
	if err != nil {
		return nil, err
	}
	return splitRawFormat(content)
}

// splitRawFormat turns the resolved content of a raw string block into format
// parts, scanning for placeholder references. A backslash before $( escapes the
// placeholder introducer and is omitted from the literal text. Other backslashes
// remain literal, as they are in a plain raw string block.
func splitRawFormat(content string) ([]formatPart, error) {
	var parts []formatPart
	var sb strings.Builder
	for len(content) > 0 {
		i := strings.IndexAny(content, `\$`)
		if i < 0 {
			sb.WriteString(content)
			break
		}
		sb.WriteString(content[:i])
		switch {
		case content[i] == '\\' && strings.HasPrefix(content[i:], `\$(`):
			sb.WriteString("$(")
			content = content[i+3:]
		case content[i] == '$' && strings.HasPrefix(content[i:], "$("):
			name, end, err := scanPlaceholderAt(content, i)
			if err != nil {
				return nil, err
			}
			parts = appendText(parts, sb.String())
			sb.Reset()
			parts = append(parts, formatPart{kind: partPlaceholder, name: name})
			content = content[end:]
		default:
			sb.WriteByte(content[i])
			content = content[i+1:]
		}
	}
	parts = appendText(parts, sb.String())
	return parts, nil
}

// scanPlaceholderAt reads a "$(name)" reference starting at index i of s and
// returns the name together with the index just past the closing parenthesis.
func scanPlaceholderAt(s string, i int) (name string, end int, err error) {
	j := i + 2 // skip "$("
	for ; j < len(s); j++ {
		r, w := utf8.DecodeRuneInString(s[j:])
		if r == ')' {
			name := s[i+2 : j]
			if name == "" {
				return "", 0, errors.New("empty placeholder name")
			}
			return name, j + w, nil
		}
		if !isPlaceholderChar(r) {
			return "", 0, fmt.Errorf("invalid placeholder name: %c", r)
		}
	}
	return "", 0, errors.New("unterminated placeholder")
}

// lexPipeString lexes a pipe string (| ... to end of line)
func (l *Lexer) lexPipeString(lval *yySymType) int {
	l.advance() // consume |

	var sb strings.Builder

	// Read until end of line
	for l.peek() != 0 && l.peek() != '\n' {
		sb.WriteRune(l.advance())
	}

	// Trim the result
	lval.str = strings.TrimSpace(sb.String())
	l.lastTok = STRING
	return STRING
}

// lexPlaceholder lexes a placeholder of the form $(name), where name is one or
// more alphanumeric characters, underscores or colons.
func (l *Lexer) lexPlaceholder(lval *yySymType) int {
	startLoc := l.location()
	l.advance() // consume $
	l.advance() // consume (

	var sb strings.Builder
	for {
		r := l.peek()
		if r == 0 {
			l.err = &ParseError{Message: "unterminated placeholder", Location: startLoc}
			return 0
		}
		if r == ')' {
			l.advance() // consume )
			break
		}
		if !isPlaceholderChar(r) {
			l.err = &ParseError{
				Message:  fmt.Sprintf("invalid placeholder name: %c", r),
				Location: l.location(),
			}
			return 0
		}
		sb.WriteRune(l.advance())
	}

	name := sb.String()
	if name == "" {
		l.err = &ParseError{Message: "empty placeholder name", Location: startLoc}
		return 0
	}

	lval.str = name
	l.lastTok = PLACEHOLDER
	return PLACEHOLDER
}

// resolvePlaceholder resolves a placeholder name to its value.
// It first checks the resolver (if present), then the string resolver (if
// present), then falls back to the defaults map.
// If no value is found and no resolver is set, it returns an error.
// If no value is found but a resolver is set, it returns nil (entry will be removed).
//
// loc is the location reported by an error about this placeholder: the use site
// for a placeholder in the tree, and the placeholder's own position for one used
// as a default value.
func (l *Lexer) resolvePlaceholder(name string, loc Location) (*value, error) {
	// First check the resolver
	if l.resolver != nil {
		v, ok := l.resolver(name)
		if ok {
			val, err := newValueFromAny(v, loc)
			if err != nil {
				return nil, atLocation(loc, fmt.Sprintf("invalid value for placeholder %q: %v", name, err))
			}
			return val, nil
		}
	}

	// Then check the string resolver: its answer is lexed and parsed as a
	// Tickle value, so it is converted to the type the string spells.
	if l.stringResolver != nil {
		if s, ok := l.stringResolver(name); ok {
			val, err := parseStringValue(s, loc)
			if err != nil {
				return nil, atLocation(loc, fmt.Sprintf("invalid value for placeholder %q: %v", name, err))
			}
			return val, nil
		}
	}

	// Check defaults defined in the file
	if dv, ok := l.defaults[name]; ok {
		// A default value may itself be a placeholder, as in
		//
		//	a = $(b)
		//	b = 1
		//
		// so the default is followed until it holds an ordinary value. This
		// happens at resolution time rather than during parsing, which is what
		// lets the chain be written in any order.
		if dv.pendingPlaceholder() {
			if l.resolving[dv.name] {
				return nil, atLocation(loc, fmt.Sprintf("placeholder default %q refers to itself", dv.name))
			}
			if l.resolving == nil {
				l.resolving = make(map[string]bool)
			}
			l.resolving[dv.name] = true
			next, err := l.resolvePlaceholder(dv.name, dv.location)
			delete(l.resolving, dv.name)
			if err != nil {
				return nil, err
			}
			if next == nil {
				return nil, nil
			}
			return next, nil
		}
		return dv, nil
	}

	// No value found. A resolver - of either kind - that has no value for the
	// placeholder means the entry is dropped; without any resolver at all, an
	// unresolved placeholder is an error.
	if l.resolver == nil && l.stringResolver == nil {
		return nil, atLocation(loc, fmt.Sprintf("unresolved placeholder: $(%s)", name))
	}
	return nil, nil
}

// lexString lexes a string literal
func (l *Lexer) lexString(lval *yySymType, quote rune) int {
	l.advance() // consume opening quote
	var sb strings.Builder

	for {
		r := l.peek()
		if r == 0 {
			l.err = &ParseError{
				Message:  "unterminated string",
				Location: l.location(),
			}
			return 0
		}
		if r == '\n' {
			l.err = &ParseError{
				Message:  "string cannot span multiple lines",
				Location: l.location(),
			}
			return 0
		}
		if r == quote {
			l.advance() // consume closing quote
			break
		}
		if r == '\\' {
			l.advance() // consume backslash
			escaped := l.advance()
			if !isEscapeRune(escaped) {
				l.err = &ParseError{
					Message:  fmt.Sprintf("invalid escape sequence: \\%c", escaped),
					Location: l.location(),
				}
				return 0
			}
			sb.WriteRune(escapeRune(escaped))
			continue
		}
		sb.WriteRune(l.advance())
	}

	lval.str = sb.String()
	l.lastTok = STRING
	return STRING
}

// lexRawString lexes a raw string block (~~~...~~~)
func (l *Lexer) lexRawString(lval *yySymType) int {
	s, err := l.readRawBlock()
	if err != nil {
		l.err = err
		return 0
	}
	lval.str = s
	l.lastTok = STRING
	return STRING
}

// readRawBlock consumes a raw string block starting at the current position
// (which must be the opening "~~~") and returns its resolved content: leading
// indentation stripped, tabs expanded and backslash continuations applied.
func (l *Lexer) readRawBlock() (string, error) {
	// Consume opening ~~~
	l.advance() // ~
	l.advance() // ~
	l.advance() // ~

	// Skip to end of line
	for l.peek() != 0 && l.peek() != '\n' {
		if l.peek() != ' ' && l.peek() != '\t' && l.peek() != '\r' {
			return "", &ParseError{
				Message:  "unexpected content after opening ~~~",
				Location: l.location(),
			}
		}
		l.advance()
	}
	if l.peek() == '\n' {
		l.advance()
	}

	// Read lines until we find a line ending with ~~~
	var lines []string
	baseIndent := -1

	for {
		if l.pos >= len(l.input) {
			return "", &ParseError{
				Message:  "unclosed raw string block",
				Location: l.location(),
			}
		}

		// Read current line
		lineStart := l.pos
		indent := 0
		for l.peek() == ' ' {
			l.advance()
			indent++
		}
		for l.peek() == '\t' {
			l.advance()
			indent += 4 // treat tab as 4 spaces
		}

		// Find the end of the line, remembering where the content starts (after
		// any indentation). Advancing by runes keeps multi-byte characters intact.
		contentStart := l.pos
		for l.peek() != 0 && l.peek() != '\n' {
			l.advance()
		}
		lineEnd := l.pos

		line := l.input[contentStart:lineEnd]
		trimmedLine := strings.TrimRight(line, " \t\r")

		if trimmedLine == "~~~" {
			// End of raw string block
			if l.peek() == '\n' {
				l.advance()
			}
			break
		}

		// Store line with its content
		fullLine := l.input[lineStart:lineEnd]
		lines = append(lines, fullLine)

		// Track minimum indent for non-empty lines
		if len(strings.TrimSpace(fullLine)) > 0 && (baseIndent == -1 || indent < baseIndent) {
			baseIndent = indent
		}

		if l.peek() == '\n' {
			l.advance()
		}
	}

	if baseIndent == -1 {
		baseIndent = 0
	}

	// Process lines: expand tabs, remove base indentation
	var rawLines []string
	for _, line := range lines {
		if len(line) == 0 || len(strings.TrimSpace(line)) == 0 {
			rawLines = append(rawLines, "")
			continue
		}

		// First, expand all tabs to spaces
		expanded := expandTabs(line, 4)

		// Remove base indentation (now in spaces)
		if len(expanded) >= baseIndent {
			expanded = expanded[baseIndent:]
		}

		rawLines = append(rawLines, strings.TrimRight(expanded, "\r"))
	}

	// Apply backslash continuations. A line ending with a single backslash has
	// the newline that follows it removed, merging it with the line below -
	// which includes a blank line, whose content is empty but whose own newline
	// still terminates the merged result. A blank line therefore never cancels a
	// pending continuation; it is simply merged into the line above.
	var result strings.Builder
	continued := false
	for i, line := range rawLines {
		if i > 0 && !continued {
			result.WriteRune('\n')
		}

		// A line ending in two backslashes is not a continuation: one of the
		// backslashes is kept as a literal.
		if strings.HasSuffix(line, "\\\\") {
			line = line[:len(line)-1] // remove one backslash (\\ -> \)
		} else if strings.HasSuffix(line, "\\") {
			line = line[:len(line)-1] // remove the trailing backslash
			continued = true
		} else {
			continued = false
		}

		result.WriteString(line)
	}

	// Add trailing newline, unless the last line continued into nothing
	if !continued {
		result.WriteRune('\n')
	}

	return result.String(), nil
}

// lexNumber lexes a number literal
func (l *Lexer) lexNumber(lval *yySymType) int {
	var sb strings.Builder
	startPos := l.pos
	startLoc := l.location()

	// Handle sign. A sign applies only to plain integers and floating point
	// numbers: prefixed numbers (0x, 0o, 0d, 0b) and suffixed numbers (size and
	// duration suffixes) are unsigned, so a sign in front of them is an error.
	hasSign := l.peek() == '+' || l.peek() == '-'
	sign := int64(1)
	if hasSign {
		if l.peek() == '-' {
			sign = -1
		}
		l.advance()
	}

	// The literal as it was written, used to quote the offending input in error
	// messages.
	literal := func() string {
		return l.input[startPos:l.pos]
	}

	// Check for hex, octal, binary, or decimal prefix
	if l.peek() == '0' {
		next := l.peekN(1)
		if isNumberPrefix(next) && hasSign {
			// Consume the prefix so the reported literal is the whole
			// offending number, not just the sign.
			l.advance() // 0
			l.advance()
			for isDigitOrPrefixDigit(l.peek(), next) {
				l.advance()
			}
			l.err = &ParseError{
				Message:  fmt.Sprintf("sign is not allowed on prefixed number %q: 0x, 0o, 0d and 0b numbers are unsigned", literal()),
				Location: startLoc,
			}
			return 0
		}
		if next == 'x' || next == 'X' {
			// Hexadecimal
			l.advance() // 0
			l.advance() // x
			for isHexDigit(l.peek()) {
				sb.WriteRune(l.advance())
			}
			val, err := strconv.ParseUint(sb.String(), 16, 64)
			if err != nil {
				l.err = &ParseError{Message: "invalid hex number", Location: startLoc}
				return 0
			}
			lval.uint64Val = val
			l.lastTok = UINT64
			return UINT64
		}
		if next == 'b' || next == 'B' {
			// Binary
			l.advance() // 0
			l.advance() // b
			for isBinaryDigit(l.peek()) {
				sb.WriteRune(l.advance())
			}
			val, err := strconv.ParseUint(sb.String(), 2, 64)
			if err != nil {
				l.err = &ParseError{Message: "invalid binary number", Location: startLoc}
				return 0
			}
			lval.uint64Val = val
			l.lastTok = UINT64
			return UINT64
		}
		if next == 'o' || next == 'O' {
			// Octal
			l.advance() // 0
			l.advance() // o
			for isOctalDigit(l.peek()) {
				sb.WriteRune(l.advance())
			}
			val, err := strconv.ParseUint(sb.String(), 8, 64)
			if err != nil {
				l.err = &ParseError{Message: "invalid octal number", Location: startLoc}
				return 0
			}
			lval.uint64Val = val
			l.lastTok = UINT64
			return UINT64
		}
		if next == 'd' || next == 'D' {
			// Decimal unsigned
			l.advance() // 0
			l.advance() // d
			for isDigit(l.peek()) {
				sb.WriteRune(l.advance())
			}
			val, err := strconv.ParseUint(sb.String(), 10, 64)
			if err != nil {
				l.err = &ParseError{Message: "invalid decimal unsigned number", Location: startLoc}
				return 0
			}
			lval.uint64Val = val
			l.lastTok = UINT64
			return UINT64
		}
	}

	// Read the number. A leading digit is mandatory, so ".5" is not a
	// number and stays available to the key syntax, and "1." is an error
	// rather than a silent 1. The dot belongs to the number only when a
	// digit follows it, so "1.5.2" is not swallowed whole.
	//
	// Leading zeroes are not allowed: "0" itself, and a prefixed number
	// such as 0x1f, are the only forms that start with a zero. Reading
	// "0123" as 123 would silently accept an ambiguous literal (octal?)
	// instead of reporting it, so it is an error at the zero.
	if !isDigit(l.peek()) {
		l.err = &ParseError{Message: "expected number", Location: startLoc}
		return 0
	}
	if l.peek() == '0' {
		l.advance() // consume the zero itself
		sb.WriteRune('0')
		if isDigit(l.peek()) {
			// Consume the rest so the reported literal is the whole
			// offending number, not just the zero.
			for isDigit(l.peek()) {
				l.advance()
			}
			l.err = &ParseError{
				Message:  fmt.Sprintf("leading zeroes are not allowed in number %q", literal()),
				Location: startLoc,
			}
			return 0
		}
		// A bare zero: the dot and exponent handling below apply to it
		// like any other digit run ("0.5", "0e3").
	} else {
		for isDigit(l.peek()) {
			sb.WriteRune(l.advance())
		}
	}

	hasDecimal := false
	if l.peek() == '.' && isDigit(l.peekN(1)) {
		sb.WriteRune(l.advance())
		hasDecimal = true
		for isDigit(l.peek()) {
			sb.WriteRune(l.advance())
		}
	}

	// Optional exponent: 1e3, 1.5E-2. The exponent is part of the same literal,
	// so it is subject to the same sign and suffix rules as the mantissa:
	// "1e3kb" is a suffixed number, not a float.
	//
	// "e" only starts an exponent when a digit follows it, so that the exabyte
	// suffix (1eb) and bare keys such as e and ms keep working.
	if r := l.peek(); (r == 'e' || r == 'E') && hasExponentDigits(l.pos, l.input) {
		sb.WriteRune(l.advance())
		if r := l.peek(); r == '+' || r == '-' {
			sb.WriteRune(l.advance())
		}
		for isDigit(l.peek()) {
			sb.WriteRune(l.advance())
		}
		// A number with an exponent is a floating point number even when it has
		// no decimal point (1e3), which is also what makes strconv.ParseFloat
		// accept it.
		hasDecimal = true
	}

	numStr := sb.String()

	// Check for suffix
	suffix := l.readSuffix()

	// Size and duration suffixes apply only to integers: the value of a
	// suffixed number is multiplied by the suffix multiplier and kept as an
	// unsigned integer (or a duration), so a fractional value cannot be
	// represented. Check the fractional case first, because it is the more
	// fundamental of the two problems ("-1.5h" is not a duration either way).
	if suffix != "" && hasDecimal {
		l.err = &ParseError{
			Message:  fmt.Sprintf("floating point number %q cannot have a %q suffix: suffixed numbers must be integers", literal(), suffix),
			Location: startLoc,
		}
		return 0
	}
	if suffix != "" && hasSign {
		l.err = &ParseError{
			Message:  fmt.Sprintf("sign is not allowed on suffixed number %q (suffixed numbers are unsigned integers)", literal()),
			Location: startLoc,
		}
		return 0
	}

	if hasDecimal {
		// Floating point number
		val, err := strconv.ParseFloat(numStr, 64)
		if err != nil {
			l.err = &ParseError{Message: "invalid floating point number", Location: startLoc}
			return 0
		}
		lval.float64Val = float64(sign) * val
		l.lastTok = FLOAT64
		return FLOAT64
	}

	if suffix != "" {
		val, err := strconv.ParseUint(numStr, 10, 64)
		if err != nil {
			l.err = &ParseError{Message: "invalid number", Location: startLoc}
			return 0
		}

		// Check if it's a time duration suffix
		if isDurationSuffix(suffix) {
			multiplier := getDurationMultiplier(suffix)
			lval.durationVal = time.Duration(val) * multiplier
			l.lastTok = DURATION
			return DURATION
		}

		// Size suffix - return as unsigned integer
		multiplier := getSizeMultiplier(suffix)
		if multiplier == 0 {
			l.err = &ParseError{Message: fmt.Sprintf("unknown suffix: %s", suffix), Location: startLoc}
			return 0
		}
		lval.uint64Val = val * multiplier
		l.lastTok = UINT64
		return UINT64
	}

	// Signed integer
	val, err := strconv.ParseInt(numStr, 10, 64)
	if err != nil {
		l.err = &ParseError{Message: "invalid integer", Location: startLoc}
		return 0
	}
	lval.int64Val = sign * val
	l.lastTok = INT64
	return INT64
}

// hasExponentDigits reports whether the letters starting at bytePos form an
// exponent, that is, an "e" or "E" followed by digits (with an optional sign
// before them). Only looking forward keeps the rule local to the number being
// read: 1e3 is an exponent, 1eb is the exabyte suffix, and "a: e" is still a
// bare key. An "e" with no digits behind it is not an exponent and is left for
// the suffix or key syntax to handle.
func hasExponentDigits(bytePos int, input string) bool {
	if bytePos >= len(input) {
		return false
	}
	i := bytePos + 1
	if i < len(input) && (input[i] == '+' || input[i] == '-') {
		i++
	}
	return i < len(input) && isDigit(rune(input[i]))
}

// readSuffix reads a potential suffix (kb, mb, gb, tb, pb, eb, ns, us, ms, s, m, h).
// It only consumes ASCII bytes and leaves the position untouched when there is no
// matching suffix.
//
// Only lowercase suffixes are recognised: the spec lists the suffixes in
// lowercase and never says the spelling is case-insensitive, so 5KB is not a
// kilobyte. Matching case-sensitively also keeps the position untouched on a
// near-miss, so "k: 5KB" is reported as a syntax error rather than as a number
// followed by junk.
func (l *Lexer) readSuffix() string {
	rest := l.input[l.pos:]

	// Check for two-letter suffixes first
	if len(rest) >= 2 {
		two := rest[:2]
		switch two {
		case "kb", "mb", "gb", "tb", "pb", "eb", "ns", "us", "ms":
			l.advance()
			l.advance()
			return two
		}
	}

	// Check for single-letter suffixes
	if len(rest) >= 1 {
		one := rest[:1]
		switch one {
		case "s", "m", "h":
			l.advance()
			return one
		}
	}

	return ""
}

// isDurationSuffix checks if the suffix is a time duration suffix. The suffix
// is always lowercase, since readSuffix only recognises lowercase suffixes.
func isDurationSuffix(suffix string) bool {
	switch suffix {
	case "ns", "us", "ms", "s", "m", "h":
		return true
	default:
		return false
	}
}

// getDurationMultiplier returns the time.Duration multiplier for a duration suffix
func getDurationMultiplier(suffix string) time.Duration {
	switch suffix {
	case "ns":
		return time.Nanosecond
	case "us":
		return time.Microsecond
	case "ms":
		return time.Millisecond
	case "s":
		return time.Second
	case "m":
		return time.Minute
	case "h":
		return time.Hour
	default:
		return 0
	}
}

// getSizeMultiplier returns the multiplier for a size suffix
func getSizeMultiplier(suffix string) uint64 {
	switch suffix {
	case "kb":
		return 1 << 10
	case "mb":
		return 1 << 20
	case "gb":
		return 1 << 30
	case "tb":
		return 1 << 40
	case "pb":
		return 1 << 50
	case "eb":
		return 1 << 60
	default:
		return 0
	}
}

// lexIdent lexes an identifier or keyword. If the identifier is followed by '='
// (after optional whitespace on the same line), it is returned as DEFAULT_NAME
// to indicate a placeholder default definition.
func (l *Lexer) lexIdent(lval *yySymType) int {
	var sb strings.Builder
	for {
		r := l.peek()
		if isBareKeyChar(r) {
			sb.WriteRune(l.advance())
		} else {
			break
		}
	}

	ident := sb.String()
	if ident == "" {
		l.err = &ParseError{
			Message:  fmt.Sprintf("unexpected character: %c", l.peek()),
			Location: l.location(),
		}
		return 0
	}

	// Check for keywords
	switch ident {
	case "true":
		lval.boolVal = true
		l.lastTok = BOOL
		return BOOL
	case "false":
		lval.boolVal = false
		l.lastTok = BOOL
		return BOOL
	}

	// If the identifier is followed by '=', it's a default placeholder name
	if l.nextNonSpaceIsEquals() {
		lval.str = ident
		l.lastTok = DEFAULT_NAME
		return DEFAULT_NAME
	}

	lval.str = ident
	l.lastTok = IDENT
	return IDENT
}

// isPlaceholderChar reports whether r is a valid placeholder name character:
// an ASCII letter, digit, underscore or colon.
func isPlaceholderChar(r rune) bool {
	return (r >= 'a' && r <= 'z') ||
		(r >= 'A' && r <= 'Z') ||
		(r >= '0' && r <= '9') ||
		r == '_' ||
		r == ':'
}

// isBareKeyStart reports whether r may start a bare (unquoted) key. The bare key
// character set is ASCII only: the specification defines a bare key as consisting
// of "only the lower-and-upper case letters, digits, and underscore". A
// non-ASCII character such as ü is therefore not a bare key character, so
// Türkçe: 1 is a syntax error and the key has to be quoted.
func isBareKeyStart(r rune) bool {
	return isASCIILetter(r) || r == '_'
}

// isBareKeyChar reports whether r may appear inside a bare (unquoted) key.
func isBareKeyChar(r rune) bool {
	return isASCIILetter(r) || isDigit(r) || r == '_'
}

// isASCIILetter reports whether r is an ASCII letter. Unicode letters are
// deliberately excluded, matching the bare key rule; isDigit is ASCII-only for
// the same reason.
func isASCIILetter(r rune) bool {
	return (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z')
}

// isDigit reports whether r is an ASCII digit. Unicode decimal digits (such as
// Arabic-Indic or circled numbers) are deliberately excluded: they are not valid
// in Tickle number literals, and bare keys are ASCII-only to begin with.
func isDigit(r rune) bool {
	return r >= '0' && r <= '9'
}

// isNumberPrefix reports whether r introduces a prefixed number literal
// (0x, 0o, 0d or 0b). Prefixed numbers are unsigned, so they may not be signed.
func isNumberPrefix(r rune) bool {
	switch r {
	case 'x', 'X', 'o', 'O', 'd', 'D', 'b', 'B':
		return true
	default:
		return false
	}
}

// isDigitOrPrefixDigit reports whether r is a digit valid in a number prefixed
// by prefix. It is only used to consume a signed prefixed number in full so that
// error messages can quote it.
func isDigitOrPrefixDigit(r, prefix rune) bool {
	switch prefix {
	case 'x', 'X':
		return isHexDigit(r)
	case 'o', 'O':
		return isOctalDigit(r)
	case 'b', 'B':
		return isBinaryDigit(r)
	default: // 'd', 'D'
		return isDigit(r)
	}
}

// isHexDigit checks if a rune is a hex digit
func isHexDigit(r rune) bool {
	return isDigit(r) || (r >= 'a' && r <= 'f') || (r >= 'A' && r <= 'F')
}

// isOctalDigit checks if a rune is an octal digit
func isOctalDigit(r rune) bool {
	return r >= '0' && r <= '7'
}

// isBinaryDigit checks if a rune is a binary digit
func isBinaryDigit(r rune) bool {
	return r == '0' || r == '1'
}

// expandTabs expands tabs to spaces with the given tab width
func expandTabs(s string, tabWidth int) string {
	var result strings.Builder
	col := 0
	for _, r := range s {
		if r == '\t' {
			spaces := tabWidth - (col % tabWidth)
			for range spaces {
				result.WriteRune(' ')
			}
			col += spaces
		} else {
			result.WriteRune(r)
			col++
		}
	}
	return result.String()
}
