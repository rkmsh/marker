package markdown

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Entry represents a command and its output to be appended to a markdown file.
type Entry struct {
	Command string
	Output  string
	Lang    string
	Prompt  string
}

// Format renders Entry as a fenced markdown code block.
func Format(e Entry) string {
	lang := e.Lang
	if lang == "" {
		lang = "sh"
	}

	var body strings.Builder
	if e.Command != "" {
		body.WriteString(e.Prompt)
		body.WriteString(strings.TrimSpace(e.Command))
	}

	out := strings.TrimRight(e.Output, "\r\n")
	if out != "" {
		if body.Len() > 0 {
			body.WriteByte('\n')
		}
		body.WriteString(out)
	}

	fence := chooseFence(body.String())

	var sb strings.Builder
	sb.WriteString(fence)
	sb.WriteString(lang)
	sb.WriteByte('\n')
	if body.Len() > 0 {
		sb.WriteString(body.String())
		sb.WriteByte('\n')
	}
	sb.WriteString(fence)
	sb.WriteByte('\n')
	return sb.String()
}

// chooseFence returns a backtick fence longer than any backtick run in content.
func chooseFence(content string) string {
	maxRun := 2
	cur := 0
	for i := 0; i < len(content); i++ {
		if content[i] == '`' {
			cur++
			if cur > maxRun {
				maxRun = cur
			}
		} else {
			cur = 0
		}
	}
	return strings.Repeat("`", maxRun+1)
}

// Append writes the formatted Entry to filePath, creating parent directories
// and the file if they do not exist.
func Append(filePath string, e Entry) error {
	if filePath == "" {
		return fmt.Errorf("output markdown file is not configured; run `marker -o <path>` first")
	}

	dir := filepath.Dir(filePath)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("create output directory %s: %w", dir, err)
	}

	prefix := ""
	if info, err := os.Stat(filePath); err == nil && info.Size() > 0 {
		tail, err := readTail(filePath, 2)
		if err == nil {
			switch {
			case strings.HasSuffix(tail, "\n\n"):
				prefix = ""
			case strings.HasSuffix(tail, "\n"):
				prefix = "\n"
			default:
				prefix = "\n\n"
			}
		}
	}

	f, err := os.OpenFile(filePath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return fmt.Errorf("open output file %s: %w", filePath, err)
	}
	defer f.Close()

	block := prefix + Format(e)
	if _, err := f.WriteString(block); err != nil {
		return fmt.Errorf("write to output file %s: %w", filePath, err)
	}
	return nil
}

func readTail(path string, n int64) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil {
		return "", err
	}
	size := info.Size()
	if size == 0 {
		return "", nil
	}
	offset := size - n
	if offset < 0 {
		offset = 0
	}
	buf := make([]byte, size-offset)
	if _, err := f.ReadAt(buf, offset); err != nil {
		return "", err
	}
	return string(buf), nil
}
