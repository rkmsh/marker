package capture

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var (
	ansiCSIRegex = regexp.MustCompile(`\x1b\[[0-9;?]*[ -/]*[@-~]`)
	ansiOSCRegex = regexp.MustCompile(`\x1b\][^\x07\x1b]*(\x07|\x1b\\)`)
	zshHistRegex = regexp.MustCompile(`^:\s*\d+:\d+;`)
	pipeMarkerRe = regexp.MustCompile(`\|\s*(?:[^\s|]*/)?(?:marker|md)(?:\s.*)?$`)
	lastPipeRe   = regexp.MustCompile(`\|\s*[^|"']*$`)
)

// StripANSI removes ANSI escape codes (colors, cursor movement, OSC sequences) from s.
func StripANSI(s string) string {
	s = ansiOSCRegex.ReplaceAllString(s, "")
	s = ansiCSIRegex.ReplaceAllString(s, "")
	return s
}

// ExtractPipedCommand strips the trailing "| marker ..." portion from a shell command line.
// If no "| marker" suffix is present, it returns the trimmed input as-is.
func ExtractPipedCommand(rawLine string) string {
	line := strings.TrimSpace(rawLine)
	if line == "" {
		return ""
	}
	if zshHistRegex.MatchString(line) {
		line = zshHistRegex.ReplaceAllString(line, "")
		line = strings.TrimSpace(line)
	}
	loc := pipeMarkerRe.FindStringIndex(line)
	if loc != nil {
		return strings.TrimSpace(line[:loc[0]])
	}
	if loc := lastPipeRe.FindStringIndex(line); loc != nil {
		return strings.TrimSpace(line[:loc[0]])
	}
	return line
}

// DetectCommand attempts to determine the command that was piped into marker.
// Precedence:
//  1. Explicit command string (-c flag)
//  2. MARKER_LAST_CMD environment variable
//  3. Shell hook temp file ($TMPDIR/marker-cmd-<ppid>)
//  4. Shell history file ($HISTFILE, ~/.zsh_history, ~/.bash_history)
func DetectCommand(explicitCmd string) string {
	if cmd := strings.TrimSpace(explicitCmd); cmd != "" {
		return cmd
	}

	if envCmd := strings.TrimSpace(os.Getenv("MARKER_LAST_CMD")); envCmd != "" {
		return ExtractPipedCommand(envCmd)
	}

	hookFile := filepath.Join(os.TempDir(), fmt.Sprintf("marker-cmd-%d", os.Getppid()))
	if data, err := os.ReadFile(hookFile); err == nil {
		if cmd := ExtractPipedCommand(string(data)); cmd != "" {
			return cmd
		}
	}

	if cmd := findInHistory(); cmd != "" {
		return cmd
	}

	return ""
}

func findInHistory() string {
	var candidates []string
	if histFile := os.Getenv("HISTFILE"); histFile != "" {
		candidates = append(candidates, histFile)
	}
	if home, err := os.UserHomeDir(); err == nil {
		candidates = append(candidates,
			filepath.Join(home, ".zsh_history"),
			filepath.Join(home, ".bash_history"),
		)
	}

	for _, path := range candidates {
		if cmd := scanHistoryFile(path); cmd != "" {
			return cmd
		}
	}
	return ""
}

func scanHistoryFile(path string) string {
	f, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer f.Close()

	// Keep the last matching line in the file.
	var lastMatch string
	scanner := bufio.NewScanner(f)
	// Increase buffer to handle long history lines.
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for scanner.Scan() {
		line := scanner.Text()
		if pipeMarkerRe.MatchString(line) {
			if extracted := ExtractPipedCommand(line); extracted != "" {
				lastMatch = extracted
			}
		}
	}
	return lastMatch
}
