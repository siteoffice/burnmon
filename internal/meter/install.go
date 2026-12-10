package meter

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

// Command is the status line command the install writes. It names a program on
// the PATH, because a path with backslashes can fail without a visible error.
const Command = "znd meter write"

// ChainKey is the znd.json key that holds the status line command the user had
// before the install.
const ChainKey = "meter_chain"

func parseObject(b []byte) (map[string]json.RawMessage, error) {
	obj := map[string]json.RawMessage{}
	if len(bytes.TrimSpace(b)) == 0 {
		return obj, nil
	}
	if err := json.Unmarshal(b, &obj); err != nil || obj == nil {
		if err == nil {
			err = errors.New("not a JSON object")
		}
		return nil, fmt.Errorf("the Claude Code settings file is not a JSON object: %w", err)
	}
	return obj, nil
}

// statusLineOf reads the statusLine entry: its keys and its command. A missing
// or null entry gives nil keys. An entry that is not a command is an error.
func statusLineOf(obj map[string]json.RawMessage) (map[string]json.RawMessage, string, error) {
	raw, ok := obj["statusLine"]
	if !ok || string(bytes.TrimSpace(raw)) == "null" {
		return nil, "", nil
	}
	var sl map[string]json.RawMessage
	if err := json.Unmarshal(raw, &sl); err != nil || sl == nil {
		return nil, "", errors.New("statusLine is not an object: nothing is changed")
	}
	var typ, cmd string
	_ = json.Unmarshal(sl["type"], &typ)
	_ = json.Unmarshal(sl["command"], &cmd)
	if typ != "command" || cmd == "" {
		return nil, "", errors.New("statusLine is not of type command: nothing is changed")
	}
	return sl, cmd, nil
}

func encode(obj map[string]json.RawMessage) ([]byte, error) {
	b, err := json.MarshalIndent(obj, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(b, '\n'), nil
}

// isMeterCommand is true when the command line holds the words "meter write" one
// after the other, in any case and with any spelling of the program before them:
// as the chain it would start a znd that starts a znd.
func isMeterCommand(cmd string) bool {
	w := strings.Fields(strings.ToLower(strings.NewReplacer(`"`, " ", `'`, " ").Replace(cmd)))
	for i := 0; i+1 < len(w); i++ {
		if w[i] == "meter" && w[i+1] == "write" {
			return true
		}
	}
	return false
}

// Install returns the new bytes of the Claude Code settings file: statusLine
// becomes Command. A command that was there is returned as chain, for the
// caller to keep in znd.json. Every other key stays. When the command is
// already ours, changed is false and next is nil.
func Install(claude []byte) (next []byte, chain string, changed bool, err error) {
	obj, err := parseObject(claude)
	if err != nil {
		return nil, "", false, err
	}
	sl, old, err := statusLineOf(obj)
	if err != nil {
		return nil, "", false, err
	}
	if old == Command {
		return nil, "", false, nil
	}
	if isMeterCommand(old) {
		return nil, "", false, fmt.Errorf("the status line command already runs znd meter write (%s): it cannot become the chain", old)
	}
	if sl == nil {
		sl = map[string]json.RawMessage{"type": json.RawMessage(`"command"`)}
	} else {
		chain = old
	}
	cmd, _ := json.Marshal(Command)
	sl["command"] = cmd
	raw, err := json.Marshal(sl)
	if err != nil {
		return nil, "", false, err
	}
	obj["statusLine"] = raw
	next, err = encode(obj)
	return next, chain, err == nil, err
}

// Uninstall returns the new bytes of the Claude Code settings file: the chain
// goes back as the command and the other keys stay. With no chain the
// statusLine entry goes, because it did not exist before the install. A file
// whose command is not ours is not changed (next nil, changed false).
func Uninstall(claude []byte, chain string) (next []byte, changed bool, err error) {
	obj, err := parseObject(claude)
	if err != nil {
		return nil, false, err
	}
	sl, cur, err := statusLineOf(obj)
	if err != nil || cur != Command {
		return nil, false, nil
	}
	if chain == "" {
		delete(obj, "statusLine")
	} else {
		cmd, _ := json.Marshal(chain)
		sl["command"] = cmd
		raw, err := json.Marshal(sl)
		if err != nil {
			return nil, false, err
		}
		obj["statusLine"] = raw
	}
	next, err = encode(obj)
	return next, err == nil, err
}
