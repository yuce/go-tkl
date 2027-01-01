# Tickle Configuration Language

(c) 2025-26 Yüce Tekol.
Licensed under Apache 2.0.

## Configuration Structure

The top level is made of key-value pairs separated by the colon (`:`) character.
Key-value pairs may be optionally separated by a single comma (`,`).
Keys are strings, and values may be one of the data types explained in the next section.
A key must be a string wrapped with double-quotes (`"`), unless it consists of only the lower-and-upper case letters, digits, and underscore.
In that case, the key can be written without quotes.
A quoted key is a single key: the dot (`.`) inside it is part of the key and does not nest, so `"a.b": 1` is the key `a.b`, not a `b` key inside an `a` map.
The bare key character set is ASCII only.
Any other character - a letter with diacritics, a Cyrillic or Greek letter, a CJK ideograph - is not a bare key character, so such a key has to be quoted: `"Türkçe": 1` is valid, whereas `Türkçe: 1` is not.

`true` and `false` are the boolean values defined below, not keys.
They lex as booleans wherever they appear, so `true: 1` is a syntax error;
write `"true": 1` to use the word as a key.

Here is a sample Tickle file:
```
key1: "VALUE1"
key2: 10
"key 3": true
"key 5": {
    key_a: 3.14
}
key_6: [
    "item1"
    true
    "item3"
    4
    | some string value
    
]
```

It is an error to specify the same key more than once.
A key may not be empty: writing `"": 1` is an error.

Nested map values may be accessed by separating the keys by a dot (`.`).
Only an unquoted dot nests: the key parts on either side of it may be bare or quoted, and a quoted part contributes its dots to the key as it is.
For example `"a.b": 1` is the single key `a.b`, whereas `a."b.c": 1` is the `b.c` key inside an `a` map.
Bare keys must be at least one character long, so an empty part can only come from a quoted key such as `""`, which is an error.
For example the following key-value:

```
key1.key2.key3: "nested value"
```
is equivalent to the following:
```
key1: {
    key2: {
        key3: "nested value"
    }
}
```

If the specified keys already exist, corresponding values are updated, instead of overwriting them.

## Data Types

It supports signed and unsigned integers (64bit), floating point numbers (double), strings, booleans, and their lists, and maps.

Numbers are integers are signed by default, if they start with `+`, `-` or no sign, unless they have a suffix.

A decimal number may not carry leading zeroes: `0` is valid on its own, but `0123` is a syntax error rather than `123`. A zero may still begin a prefixed number (`0x`, `0o`, `0d`, `0b`) or a decimal number that starts with the bare zero followed by a fraction or exponent (`0.5`, `0e3`), and zeroes after the first digit are of course fine (`100`, `1.05`).

If a number starts with one of `0x`, `0o`, `0d`, or `0b` it is an unsigned integer:
* `0x`: a hexadecimal unsigned integer
* `0o`: an octal unsigned integer
* `0d`: a decimal unsigned integer
* `0b`: a binary unsigned integer

If a number ends with one of the following suffixes, then it is an unsigned integer:
* `kb`: Multiply its value by `1 << 10`.
* `mb`: Multiply its value by `1 << 20`.
* `gb`: multiply its value by `1 << 30`.
* `tb`: multiply its value by `1 << 40`.
* `pb`: multiply its value by `1 << 50`.
* `eb`: multiply its value by `1 << 60`.

If a number ends with one of the following suffixes, then it is an unsigned integer that reprsents a time duration:
* `ns`: Multiply its value by             `1`.
* `us`: Multiply its value by          `1000`.
* `ms`: Multiply its value by       `1000000`.
* `s`: Multiply its value  by    `1000000000`.
* `m`: Multiply its value  by   `60000000000`.
* `h`: Multiply its value  by `3600000000000`.

Suffixes are matched in lowercase only. A suffix is never case-insensitive, so `1KB` is not a kilobyte and `5MS` is not five milliseconds; each of those is a syntax error rather than a suffixed number. A suffixed number must also be a strict integer, so `1.5kb` is invalid.

The prefix letters are matched case-insensitively, unlike the suffixes: `0X10`, `0O17`, `0D12` and `0B101` are accepted, and so is the `e` of an exponent (`1E3`).

If a number has a "dot" in it, then it's a floating point number.

If a value is written in single or double quotes, then it is a string.
It's possible to escape single or double quotes in a string by prepending the backslash (`\`) character to the `"` or `'` character.
The complete set of backslash escapes in a quoted string is `\n` (newline), `\t` (tab), `\r` (carriage return), `\` (backslash), `\"` (double quote) and `\'` (single quote).
A backslash before any other character is an error: `"x\qy"` is invalid rather than the string `xqy`.
A string enclosed in single or double quotes can not span more than one line.

It is possible to create a raw, indented string block by enclosing it between a line containing only `~~~` and a line containing only `~~~`.
The opening `~~~` is followed only by whitespace.
The closing `~~~` may be indented, but it must be followed by nothing else on its line.
A longer run of tildes such as `~~~~` does not close the block, so an unterminated block is an error, as is any content after the opening `~~~`.
The indentation of the string block is determined by the **minimum** indentation of its non-empty lines, and that amount is stripped from every line.
A tab counts as four spaces when measuring indentation, and tabs are expanded to spaces before the common indentation is removed.
Leading blank lines are ignored when measuring the indentation.
Empty and whitespace-only lines are preserved as empty lines and take no part in measuring the indentation.
Blank lines at the very end of a block are preserved as empty lines.
Trailing whitespace on a line is otherwise preserved; a line consisting only of whitespace is treated as empty.
Here is an example:

```
my_indented_string:
    ~~~
    This is line 1.
    This is line 2.
        This is line 3.
            This is line 4.
    This is line 5.
    ~~~
```

When parsed `my_indented_string` will be equivalent to the following Python string:
```
This is line 1.
This is line 2.
    This is line 3.
        This is line 4.
This is line 5.
```

All lines of this example share an indentation of four spaces, so the minimum is four.
Stripping it leaves the relative indentation shown above.
If a line is indented *less* than the first line, the minimum is taken from that line instead, which shifts the whole block left:

```
k:
~~~
    This is line 1.
  This is line 2.
    This is line 3.
~~~
```

is equivalent to the string `"  This is line 1.\nThis is line 2.\n  This is line 3.\n"`, because the minimum indentation is two spaces.

Unclosed raw string blocks are invalid.

If a line in a raw string block ends with the backslash character, it removes the new line character, so that line is merged with the line below.
For example, consider raw string block:
```
~~~
This is line 1.\
This is line 2.
And this is line 3.\
~~~
```

It is equivalent to the string `"This is line 1.This is line 2.\nAnd this is line 3."`.

A blank line is merged just like any other line, so a continuation before a blank line removes only that blank line's newline.
In other words, a continuation consumes exactly one line break, whatever it is followed by, and a blank line is never a free separator.
Thus a line ending with a backslash followed by an empty line and then another line yields `"line\nnext line\n"`, not `"line\n\nnext line\n"`.
The same applies to a line consisting only of whitespace.
Because a continuation removes the newline after it, the last line of a block that ends with a backslash has no trailing newline.

A line ending with two backslashes is not a continuation.
One backslash is kept and the line is not merged.
Because the closing `~~~` is itself a line of the block, a continuation on the last line swallows the closing delimiter and leaves the block unterminated.

A line which is not in a raw string, and starts with the pipe character (`|`) is a string that spans to the end of the line.
Those kinds of strings are trimmed.
Here's an example:
```
build: [
    | rm -f hello  # Make sure hello is created anew
    | cc -o hello hello.c
    | echo "Done!"
] 
```

The code above is equivalent to the following:
```
build: [
    "rm -f hello  # Make sure hello is created anew",
    "cc -o hello hello.c",
    "echo \"Done!\"",
]    
```

If the value is `true`, then it is a true boolean value.
If the value is `false`, then it is a false boolean value.

A map is made of key-value pairs separated by colon (`:`) characters.
The map starts with the `{` character and ends with the `}` character.
A map can contain nested maps and lists.
Key-value pairs may be optionally separated by a single comma (`,`).
A key must be a string wrapped with double-quotes (`"`), unless it consists of only the lower-and-upper case letters, numbers, and underscore.
In that case, the key can be written without quotes.
A quoted key is a single key: a dot inside it does not nest.
The bare key character set is ASCII only, and `true`/`false` are boolean values rather than keys, as described in Configuration Structure.

A list is made of values, optionally separated by a single comma (`,`).
The list starts with the `[` and ends with the `]` character.
A list may contain nested lists, any other value.

## Placeholders

A placeholder contains a value that wasn't known when the configuration file was written.
Placeholders are replaced by their actual values during parsing.

A placeholder is composed of one or more alphanumeric characters (upper/lower case letters and numbers), underscores (`_`), or colons (`:`), enclosed between `$(` and `)`.

For example:
* `$(API_KEY)` – placeholder named `API_KEY`
* `$(E:USER)` – placeholder named `E:USER`
* `$(port_123)` – placeholder named `port_123`

Placeholders are written where a value is expected. The type of the resulting value depends on the actual value substituted at parse time:

```
web_api_key: $(E:SAMPLE_API_KEY)  # evaluates to a string
max_tokens: $(MAX_TOKENS)         # evaluates to an integer
enabled: $(API:enabled)           # evaluates to a boolean
```
A placeholder may also resolve to a list or a map. Slices and arrays supplied as a placeholder value become Tickle lists, and maps become Tickle maps, with their elements and values converted recursively: a slice of lists becomes a list of lists, and a map whose values include lists or maps becomes a map of lists and maps. Any scalar type is supported as an element or value, and a nil slice is an empty list.

```
servers: $(SERVERS)   # resolves to a list, e.g. []string{"a", "b"}
limits: $(LIMITS)     # resolves to a map, e.g. map[string]any{"max": 100}
```

A slice or map whose elements or values have an unsupported type is an error, as is a map with non-string keys. A map or list resolved for a placeholder may not be used inside a format string.

If a placeholder is missing, no error is raised, the corresponding entry or list item is removed.
Consider the following example:
```
a: "some-value"
b: $(MISSING)
c: {
    c1: $(MISSING)
    c2: "OK"
}
d: [ 1 $(MISSING) 3]
```
It is equivalent to the following configuration:
````
a: "some-value"
c: {
    c2: "OK"
}
d: [ 1 3]
````

### Default Placeholder Values

A default value for a placeholder can be defined within the configuration file using the `=` character.
The syntax is:

```
PLACEHOLDER = VALUE
```

A default placeholder name must be composed of one or more of upper/lower case letters, numbers, and underscore (`_`). Characters such as colon (`:`) or dot (`.`) are not allowed.

The value can be any data type supported by Tickle.

It is an error to specify the same placeholder more than once.

Here is an example:
```tickle
source = "www"

component: {
    data_source: $(source)
}
```

In this example, `$(source)` will be replaced with `"www"` during parsing, resulting in the following configuration:
```
component: {
    data_source: "www"
}
```

The `source` key is a placeholder definition, not configuration data, so it does not appear in the resulting configuration.

If a placeholder has a default value defined in the file, that default is used when no external value is provided.

A default value may itself be a placeholder, which gives a chain of defaults:

```tickle
a = $(b)
b = 1
```

A default that names itself is an error, as is a cycle between two defaults, once either of them is used.

### Placeholder Resolution Order

Placeholders are resolved once the whole configuration file has been read, so a placeholder does not have to be defined before it is used. The following configurations are equivalent:

```tickle
source = "www"
component: {
    data_source: $(source)
}
```

```tickle
component: {
    data_source: $(source)
}
source = "www"
```

This holds for a placeholder used on its own and for one embedded in a format string, and for a chain of defaults: the definitions of a chain may be written in any order.

## Format Strings

A format string is a string that contains one or more placeholders embedded within literal text.
Unlike a plain string whose entire value is a single placeholder, a format string mixes literal text and placeholders, and is rendered to its final form only after all placeholders are resolved.

A format string is written by prepending `f` to the string:

* Double-quoted: `f"Greetings $(name)"`
* Single-quoted: `f'Total Price is $(price) TL'`
* Pipe-style (single line): `f| api_$(key)`
* Multiline: a raw string block whose opening line starts with `f~~~` instead of `~~~`.

The prefix is the lowercase `f` only. An uppercase `F` is an ordinary letter, so `F"..."` is a syntax error and `F` remains a valid bare key.

A format string must contain at least one placeholder. A format string with none, such as `f"hello"`, is an error (`format string contains no placeholder`) rather than a plain string.

Here is an example using each form:

```tickle
greeting: f"Greetings $(name)"
price_message: f'Total Price is $(price) TL'
api_header: f| api_$(key)
welcome: f~~~
    Dear $(name) $(surname),

    Welcome to our site $(site_name).
~~~
```

The following is a complete example showing how format strings are resolved:

```tickle
name = "John"
surname = "Doe"
site_name = | API Central

welcome_message: f| Dear $(name) $(surname), Welcome to our site $(site_name).
```

When parsed and rendered, the output is:

```json
{
    "welcome_message": "Dear John Doe, Welcome to our site API Central."
}
```

### Escaping a placeholder

A backslash before `$(` makes the text `$(name)` literal rather than a placeholder, in every format string form: `f"\$(name)"`, `f'\$(name)'`, `f| \$(name)` and a `f~~~ ... ~~~` block containing `\$(name)` all render `$(name)` as literal text. In these forms the backslash is consumed by the escape and does not appear in the result. A format string whose only placeholder is escaped has no placeholder and is an error, like `f"hello"`.

The escape rules otherwise differ between the forms, mirroring the strings they are built on:

* In double-quoted and single-quoted format strings, `\$( ` is the only backslash escape that does not belong to the quoted-string escape set. Other backslashes behave exactly as they do in a plain quoted string: `\n`, `\t`, `\r`, `\\`, `\"` and `\'` are recognized, and a backslash before any other character is an error, including `\` before a `$` that is not followed by `(`. The escapes are consumed left to right, so `\\$(name)` is an escaped backslash followed by a real placeholder, and does not escape the `$(`.
* In pipe-style format strings, no escapes are processed at all, as in a plain pipe string: a backslash is special only when it is immediately followed by `$(`. Any other backslash is literal, including `\` before a `$` that is not followed by `(`. Because the check looks at the last backslash before the `$`, a run of backslashes directly before `$(` escapes the introducer no matter how long the run is, and the earlier backslashes remain literal.
* In block format strings, backslashes are literal, as in a plain raw string block, with the single exception of a backslash immediately followed by `$(`. A `\` before a `$` that is not followed by `(` is a literal backslash. As in pipe-style format strings, a run of backslashes directly before `$(` escapes the introducer regardless of its length, and the earlier backslashes remain literal.

Backslash continuations in a block format string work exactly as in a plain raw string block, and apply before placeholders are recognized.

Escaping does not exist outside format strings. A plain quoted string, a plain pipe string and a plain raw string block never treat `$(` as a placeholder introducer, and there `\` before `$` is not an escape: in a plain quoted string it is an error, as in `"x\qy"`, and in a plain pipe string or raw string block it is literal text.

### Missing placeholders

If any placeholder within a format string is missing (i.e., has no value and no default), the entire entry or list item containing that format string is removed, consistent with the behavior described in the [Placeholders](#placeholders) section.

## Comments

Lines starting with the `#` character are comment lines.
It is also possible to add a comment in the same line after a value.
