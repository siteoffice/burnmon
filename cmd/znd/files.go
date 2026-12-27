package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"

	"burnmon/internal/files"
	"burnmon/internal/rules"
	"burnmon/internal/store"
)

const filesUsage = "usage: znd files outputs --json [--since <hours>] [--limit <n>]\n" +
	"       znd files list --json --root <folder> [--dir <folder>]\n" +
	"       znd files peek --json --root <folder> --path <file> [--lines <n>]   (read commands)"

// runFiles is the read command files: outputs (what the agents wrote), list (one folder of a project) and
// peek (the first lines of one text file). None takes --dry-run or --yes (exit 2), none changes anything and
// none writes an audit line. A path that leaves its root exits 2 with the words of the spec and nothing on
// stdout. An error line names no path beyond the one the caller gave.
func runFiles(args []string, stdout, stderr io.Writer, d deps) int {
	if len(args) == 0 {
		fmt.Fprintln(stderr, filesUsage)
		return exitUsage
	}
	sub, rest := args[0], args[1:]
	if sub != "outputs" && sub != "list" && sub != "peek" {
		fmt.Fprintf(stderr, "unknown files command %q\n%s\n", sub, filesUsage)
		return exitUsage
	}
	opt := map[string]string{}
	allowed := map[string][]string{"outputs": {"--since", "--limit"}, "list": {"--root", "--dir"}, "peek": {"--root", "--path", "--lines"}}[sub]
	for i := 0; i < len(rest); i++ {
		a := rest[i]
		switch a {
		case "--dry-run", "--yes":
			fmt.Fprintln(stderr, "znd files is a read command: it takes no --dry-run and no --yes")
			return exitUsage
		case "--json", "-json":
			continue
		}
		known := false
		for _, name := range allowed {
			if a == name {
				known = true
			}
		}
		if !known {
			fmt.Fprintf(stderr, "unknown argument %s\n%s\n", a, filesUsage)
			return exitUsage
		}
		if i+1 >= len(rest) {
			fmt.Fprintf(stderr, "%s needs a value\n%s\n", a, filesUsage)
			return exitUsage
		}
		i++
		opt[a] = rest[i]
	}
	num := func(flag string) (int, bool) {
		v, ok := opt[flag]
		if !ok {
			return 0, true
		}
		n, err := strconv.Atoi(v)
		if err != nil || n < 0 {
			fmt.Fprintf(stderr, "%s needs a whole number\n%s\n", flag, filesUsage)
			return 0, false
		}
		return n, true
	}
	if d.files == nil {
		fmt.Fprintln(stderr, "znd files has nothing to read here")
		return exitFailed
	}
	env := d.files()
	if env.Close != nil {
		defer env.Close()
	}
	var doc interface{}
	var err error
	switch sub {
	case "outputs":
		since, ok1 := num("--since")
		limit, ok2 := num("--limit")
		if !ok1 || !ok2 {
			return exitUsage
		}
		doc = files.Outputs(env, since, limit)
	case "list":
		if opt["--root"] == "" {
			fmt.Fprintf(stderr, "znd files list needs --root\n%s\n", filesUsage)
			return exitUsage
		}
		doc, err = files.List(env, opt["--root"], opt["--dir"])
	case "peek":
		lines, ok := num("--lines")
		if !ok {
			return exitUsage
		}
		if opt["--root"] == "" || opt["--path"] == "" {
			fmt.Fprintf(stderr, "znd files peek needs --root and --path\n%s\n", filesUsage)
			return exitUsage
		}
		doc, err = files.Peek(env, opt["--root"], opt["--path"], lines)
	}
	if err != nil {
		if errors.Is(err, files.ErrOutside) {
			fmt.Fprintln(stderr, files.ErrOutside)
			return exitUsage
		}
		line, _, _ := strings.Cut(err.Error(), "\n")
		fmt.Fprintln(stderr, "znd files could not read: "+line)
		return exitFailed
	}
	b, err := json.Marshal(doc)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return exitFailed
	}
	fmt.Fprintln(stdout, string(b))
	return exitOK
}

// realFilesEnv is the environment of the real laptop: the walls of the rule files and the BurnMon store,
// opened the way znd skills opens it and only read. A store that does not exist is not created: the report
// says so in the words of the panel.
func realFilesEnv(exeDir, dataDir string) files.Env {
	walls, err := rules.WallTerms(rules.Env{ExeDir: exeDir, DataDir: dataDir})
	e := files.Env{Walls: walls, Now: time.Now}
	if err != nil {
		e.WallsError = err.Error()
	}
	path, err := store.DefaultPath()
	if err != nil {
		e.StoreReason = "no outputs list: BurnMon's store folder is not known"
		return e
	}
	if _, err := os.Stat(path); err != nil {
		e.StoreReason = "no outputs list: run BurnMon Dev once so it has read your sessions"
		return e
	}
	st, err := store.Open(path)
	if err != nil {
		// The open error names the store path, which holds the user folder, so the words carry no part of it.
		e.StoreReason = "no outputs list: BurnMon's store cannot be opened; check the store file in the BurnMon data folder"
		return e
	}
	e.Close = func() { st.Close() }
	e.Calls = func(since time.Time) ([]files.Call, error) {
		rows, err := st.OutputCalls(since)
		if err != nil {
			return nil, err
		}
		out := make([]files.Call, 0, len(rows))
		for _, r := range rows {
			out = append(out, files.Call{Path: r.Path, Tool: r.Tool, Agent: r.Agent, SessionID: r.SessionID, At: r.At, Calls: r.Calls})
		}
		return out, nil
	}
	return e
}
