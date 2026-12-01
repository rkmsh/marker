# marker

**Version:** `v0.1.0`

A lightweight, zero-dependency Go CLI tool that appends terminal commands and their output as fenced `sh` code blocks to a configurable Markdown file — built for pentesting notes, HTB writeups, and terminal logging.

---

## Features

- **Piped logging:** Pipe any command into `marker` (`ls -la | marker`) to append both the command and its output to your Markdown report.
- **Live terminal output:** Tees output to `stdout` by default so you still see command output in real time (disable with `-q` / `--no-tee`).
- **Persistent target file:** Set your active report once with `marker -o ~/htb/reports/box.md`.
- **ANSI stripping:** Automatically strips terminal color/escape codes before writing to Markdown.
- **Safe fencing:** Automatically uses longer backtick fences if command output contains ```` ``` ````.

---

## Installation

### Using `go install` (Recommended)

```sh
go install github.com/rkmsh/marker@latest
```

Ensure Go's `bin` directory is in your `PATH` (add to `~/.zshrc` or `~/.bashrc`):

```sh
export PATH="$PATH:$(go env GOPATH)/bin"
```

### Build from Source

```sh
git clone https://github.com/rkmsh/marker.git
cd marker
go build -o marker .
sudo mv marker /usr/local/bin/
```

---

## Shell Setup (Hook + `md` Alias)

To let `marker` automatically detect the command on the left side of a pipe (`cmd | md`) and give yourself a short `md` alias, add the following to your shell configuration file.

### Zsh (`~/.zshrc`)

```zsh
# Enable automatic command capture for marker
eval "$(marker init zsh)"

# Short alias for marker
alias md='marker'
```

Apply changes to your current terminal:

```zsh
source ~/.zshrc
```

### Bash (`~/.bashrc`)

```bash
# Enable automatic command capture for marker
eval "$(marker init bash)"

# Short alias for marker
alias md='marker'
```

Apply changes to your current terminal:

```bash
source ~/.bashrc
```

---

## Usage & Examples

### 1. Set the Output Markdown File

```sh
md -o ~/htb/reports/box.md
```

### 2. Pipe Commands Using `md`

```sh
ls -la | md
```

```sh
id | md
```

```sh
nmap -sC -sV 10.10.10.1 | md
```

```sh
cat /etc/passwd | grep -v nologin | md
```

```sh
# Override the command label manually if needed
curl -s http://10.10.10.1 | md -c "curl -s http://10.10.10.1"
```

```sh
# Log quietly without printing output to the terminal
find / -perm -4000 2>/dev/null | md -q
```

**Result appended to `~/htb/reports/box.md`:**

````markdown
```sh
$ ls -la
total 16
drwxr-xr-x 2 kali kali 4096 Dec  1 18:01 .
drwxr-xr-x 4 kali kali 4096 Dec  1 18:01 ..
-rw-r--r-- 1 kali kali  220 Dec  1 18:01 notes.txt
```

```sh
$ id
uid=1000(kali) gid=1000(kali) groups=1000(kali)
```
````

### 3. Run a Command Directly (No Pipe Needed)

```sh
md -- uname -a
```

---

## Flags & Subcommands

| Command / Flag | Description |
| :--- | :--- |
| `marker -o <path>` | Set/update the target Markdown file in config |
| `<cmd> \| marker` | Append piped command and output to the configured file |
| `<cmd> \| marker -c "<cmd>"` | Explicitly specify the command string when piping |
| `marker -- <cmd> [args...]` | Run a command directly and log command + output |
| `marker init <bash\|zsh>` | Print shell integration hook |
| `marker status` (`-s`) | Show current configuration |
| `marker -q` (`--no-tee`) | Do not echo piped output to stdout |
| `marker --lang <lang>` | Override Markdown code block language (default: `sh`) |
| `marker --config <path>` | Use a custom config file path |
| `marker -v` (`--version`) | Print version (`v0.1.0`) |
| `marker -h` (`--help`) | Show help message |

---

## Configuration

Configuration is stored at `~/.config/marker/config.json` (or `$XDG_CONFIG_HOME/marker/config.json`):

```json
{
  "output_file": "/home/kali/htb/reports/box.md",
  "lang": "sh",
  "prompt": "$ ",
  "tee": true,
  "strip_ansi": true
}
```

---

## Disabling the Shell Hook

To temporarily remove the hook in your current terminal session:

**Zsh:**
```zsh
add-zsh-hook -d preexec _marker_preexec
unfunction _marker_preexec
rm -f "${TMPDIR:-/tmp}/marker-cmd-$$"
```

**Bash:**
```bash
trap - DEBUG
unset -f _marker_debug_trap
rm -f "${TMPDIR:-/tmp}/marker-cmd-$$"
```

To remove it permanently, delete the `eval "$(marker init ...)"` and `alias md='marker'` lines from `~/.zshrc` or `~/.bashrc`.
