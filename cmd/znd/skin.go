package main

import (
	"encoding/json"
	"fmt"
	"io"
	"path/filepath"

	"burnmon/internal/settings"
	"burnmon/internal/skin"
)

const skinUsage = "usage: znd skin --json   (read command)"

// runSkin is the read command skin: the name of the current skin and its colours by Herdr
// colour name, for BurnMon Dev and the Control Centre. It takes neither --dry-run nor --yes
// (exit 2), changes nothing and writes no audit line. The skin is the key skin of znd.json
// (default znd-dark); its colours come from themes\<name>.json in the Herdr app home, the
// folder that holds catalog.json. A skin with no file is named in the "note" field, with
// exit 0: the apps keep their own look then.
func runSkin(args []string, stdout, stderr io.Writer, d deps) int {
	for _, a := range args {
		switch a {
		case "--dry-run", "--yes":
			fmt.Fprintln(stderr, "znd skin is a read command: it takes no --dry-run and no --yes")
			return exitUsage
		case "--json", "-json":
		default:
			fmt.Fprintf(stderr, "unknown argument %s\n%s\n", a, skinUsage)
			return exitUsage
		}
	}
	if d.settings == nil {
		fmt.Fprintln(stderr, "znd skin has no folders to read here")
		return exitFailed
	}
	env := d.settings()
	rep, err := settings.Show(env.ExeDir, env.DataDir, env.CatalogPath)
	if err != nil {
		fmt.Fprintln(stderr, settingsShowRefusal(err))
		return exitRefused
	}
	b, err := json.MarshalIndent(skin.Read(filepath.Dir(env.CatalogPath), rep.Entry("skin").Current), "", "  ")
	if err != nil {
		fmt.Fprintln(stderr, err)
		return exitFailed
	}
	fmt.Fprintln(stdout, string(b))
	return exitOK
}
