package markdown

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFormat(t *testing.T) {
	got := Format(Entry{
		Command: "ls -la",
		Output:  "total 0\ndrwxr-xr-x 2 user user 40 Dec  1 12:00 .\n",
		Lang:    "sh",
		Prompt:  "$ ",
	})

	want := "```sh\n$ ls -la\ntotal 0\ndrwxr-xr-x 2 user user 40 Dec  1 12:00 .\n```\n"
	if got != want {
		t.Fatalf("Format mismatch:\ngot:\n%s\nwant:\n%s", got, want)
	}
}

func TestFormatNestedBackticks(t *testing.T) {
	got := Format(Entry{
		Command: "cat note.md",
		Output:  "```go\nfmt.Println(1)\n```",
		Lang:    "sh",
		Prompt:  "$ ",
	})

	want := "````sh\n$ cat note.md\n```go\nfmt.Println(1)\n```\n````\n"
	if got != want {
		t.Fatalf("Format nested backticks mismatch:\ngot:\n%s\nwant:\n%s", got, want)
	}
}

func TestAppend(t *testing.T) {
	tmpDir := t.TempDir()
	outFile := filepath.Join(tmpDir, "reports", "box.md")

	if err := Append(outFile, Entry{
		Command: "whoami",
		Output:  "root\n",
		Lang:    "sh",
		Prompt:  "$ ",
	}); err != nil {
		t.Fatalf("first Append failed: %v", err)
	}

	if err := Append(outFile, Entry{
		Command: "id",
		Output:  "uid=0(root)\n",
		Lang:    "sh",
		Prompt:  "$ ",
	}); err != nil {
		t.Fatalf("second Append failed: %v", err)
	}

	data, err := os.ReadFile(outFile)
	if err != nil {
		t.Fatalf("ReadFile failed: %v", err)
	}

	want := "```sh\n$ whoami\nroot\n```\n\n```sh\n$ id\nuid=0(root)\n```\n"
	if string(data) != want {
		t.Fatalf("Append content mismatch:\ngot:\n%s\nwant:\n%s", string(data), want)
	}
}
