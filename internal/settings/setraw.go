package settings

import (
	"bytes"
	"encoding/json"
	"fmt"
)

// member is one top-level key of a settings file and the byte span of its value.
type member struct {
	name             string
	keyStart         int
	valStart, valEnd int
}

func skipSpace(b []byte, i int) int {
	for i < len(b) && (b[i] == ' ' || b[i] == '\t' || b[i] == '\r' || b[i] == '\n') {
		i++
	}
	return i
}

// stringEnd returns the index after the closing quote of the string at i.
func stringEnd(b []byte, i int) int {
	for i++; i < len(b); i++ {
		switch b[i] {
		case '\\':
			i++
		case '"':
			return i + 1
		}
	}
	return len(b)
}

// valueEnd returns the index after the JSON value that starts at i.
func valueEnd(b []byte, i int) int {
	switch b[i] {
	case '"':
		return stringEnd(b, i)
	case '{', '[':
		depth := 0
		for ; i < len(b); i++ {
			switch b[i] {
			case '"':
				i = stringEnd(b, i) - 1
			case '{', '[':
				depth++
			case '}', ']':
				depth--
				if depth == 0 {
					return i + 1
				}
			}
		}
		return len(b)
	}
	for i < len(b) && !bytes.ContainsRune([]byte(",}] \t\r\n"), rune(b[i])) {
		i++
	}
	return i
}

// SetRaw sets one string key in a settings file by editing its bytes. Every other
// byte stays: keys, values, their order, spacing and comment keys. A key that is
// not there yet goes at the end, with the indent of the last key. A key that
// repeats changes in its last place, the one json reads. Data that is not a
// valid JSON object is refused.
func SetRaw(data []byte, key, value string) ([]byte, error) {
	if !json.Valid(data) {
		return nil, fmt.Errorf("not valid JSON")
	}
	open := skipSpace(data, 0)
	if open >= len(data) || data[open] != '{' {
		return nil, fmt.Errorf("not a JSON object")
	}
	var members []member
	i := open + 1
	for {
		i = skipSpace(data, i)
		if data[i] == '}' {
			break
		}
		if data[i] == ',' {
			i++
			continue
		}
		m := member{keyStart: i}
		end := stringEnd(data, i)
		if err := json.Unmarshal(data[i:end], &m.name); err != nil {
			return nil, err
		}
		i = skipSpace(data, end) + 1 // the colon
		m.valStart = skipSpace(data, i)
		m.valEnd = valueEnd(data, m.valStart)
		i = m.valEnd
		members = append(members, m)
	}
	closeAt := i
	lit, err := json.Marshal(value)
	if err != nil {
		return nil, err
	}
	for j := len(members) - 1; j >= 0; j-- {
		if members[j].name == key {
			return splice(data, members[j].valStart, members[j].valEnd, lit), nil
		}
	}
	keyLit, err := json.Marshal(key)
	if err != nil {
		return nil, err
	}
	pair := append(append(append([]byte(nil), keyLit...), ": "...), lit...)
	if len(members) == 0 {
		return splice(data, open, closeAt+1, append(append([]byte("{\n  "), pair...), "\n}"...)), nil
	}
	last := members[len(members)-1]
	sep := []byte(", ")
	if indent, ok := lineIndent(data, last.keyStart); ok {
		sep = append([]byte(",\n"), indent...)
	}
	return splice(data, last.valEnd, last.valEnd, append(sep, pair...)), nil
}

// lineIndent returns the white space before the key at keyStart when the key
// is the first thing on its line.
func lineIndent(data []byte, keyStart int) ([]byte, bool) {
	i := keyStart
	for i > 0 && (data[i-1] == ' ' || data[i-1] == '\t') {
		i--
	}
	if i > 0 && data[i-1] == '\n' {
		return data[i:keyStart], true
	}
	return nil, false
}

func splice(data []byte, from, to int, with []byte) []byte {
	out := make([]byte, 0, len(data)+len(with))
	out = append(out, data[:from]...)
	out = append(out, with...)
	return append(out, data[to:]...)
}
