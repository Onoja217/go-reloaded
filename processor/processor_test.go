package processor

import "testing"

func TestNumberConversions(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "hexadecimal", input: "1E (hex) files", want: "30 files"},
		{name: "binary", input: "101 (bin) files", want: "5 files"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ProcessText(tt.input); got != tt.want {
				t.Fatalf("ProcessText(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}
