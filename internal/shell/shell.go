package shell

import "fmt"

// InitScript returns a shell integration snippet for bash or zsh that records
// the full command line before execution so `cmd | marker` captures `cmd`.
func InitScript(shellName string) (string, error) {
	switch shellName {
	case "zsh":
		return `# marker shell integration (add to ~/.zshrc or eval "$(marker init zsh)")
_marker_preexec() {
  printf '%s\n' "$1" > "${TMPDIR:-/tmp}/marker-cmd-$$"
}
autoload -Uz add-zsh-hook
add-zsh-hook preexec _marker_preexec
`, nil
	case "bash":
		return `# marker shell integration (add to ~/.bashrc or eval "$(marker init bash)")
_marker_debug_trap() {
  local cmd="$BASH_COMMAND"
  case "$cmd" in
    _marker_*|marker|marker\ *|*/marker|*/marker\ *|*marker-cmd-*) ;;
    *) printf '%s\n' "$cmd" > "${TMPDIR:-/tmp}/marker-cmd-$$" ;;
  esac
}
trap '_marker_debug_trap' DEBUG
`, nil
	default:
		return "", fmt.Errorf("unsupported shell %q: supported shells are bash, zsh", shellName)
	}
}
