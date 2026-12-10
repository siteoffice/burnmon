package main

// chainArgv is the command that runs the chained status line command line. Claude Code runs a status line
// command through a shell, so a command that needs one (a ~ path, a .sh script, a pipe, a variable) works there
// and must work here. Windows: Git Bash (the one Claude Code uses: CLAUDE_CODE_GIT_BASH_PATH, then the standard
// Git folders), else PowerShell 7, else Windows PowerShell. Elsewhere: sh. nil when no shell is found.
func chainArgv(goos string, getenv func(string) string, exists func(string) bool, look func(string) (string, error), chain string) []string {
	if goos != "windows" {
		return []string{"sh", "-c", chain}
	}
	var candidates []string
	if p := getenv("CLAUDE_CODE_GIT_BASH_PATH"); p != "" {
		candidates = append(candidates, p)
	}
	for _, base := range []string{getenv("ProgramFiles"), getenv("ProgramFiles(x86)"), getenv("LOCALAPPDATA") + `\Programs`} {
		if base != "" && base != `\Programs` {
			candidates = append(candidates, base+`\Git\bin\bash.exe`)
		}
	}
	for _, p := range candidates {
		if exists(p) {
			return []string{p, "-c", chain}
		}
	}
	for _, name := range []string{"pwsh", "powershell"} {
		if p, err := look(name); err == nil {
			return []string{p, "-NoProfile", "-NonInteractive", "-Command", chain}
		}
	}
	return nil
}
