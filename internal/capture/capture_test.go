package capture

import "testing"

func TestExtractPipedCommand(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{
			name: "simple pipe",
			in:   "ls -la | marker",
			want: "ls -la",
		},
		{
			name: "alias md pipe",
			in:   "ls -la | md",
			want: "ls -la",
		},
		{
			name: "custom alias pipe",
			in:   "nmap -sV 10.10.10.1 | logcmd",
			want: "nmap -sV 10.10.10.1",
		},
		{
			name: "multi-stage pipe",
			in:   "nmap -sV 10.10.10.1 | grep open | marker -c test",
			want: "nmap -sV 10.10.10.1 | grep open",
		},
		{
			name: "zsh extended history",
			in:   ": 1700000000:0;cat /etc/passwd | marker",
			want: "cat /etc/passwd",
		},
		{
			name: "no marker suffix",
			in:   "id",
			want: "id",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := ExtractPipedCommand(tc.in)
			if got != tc.want {
				t.Fatalf("ExtractPipedCommand(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestStripANSI(t *testing.T) {
	in := "\x1b[32mhello\x1b[0m world"
	want := "hello world"
	if got := StripANSI(in); got != want {
		t.Fatalf("StripANSI(%q) = %q, want %q", in, got, want)
	}
}
