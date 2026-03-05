package processor

import "testing"

func TestHexConversion(t *testing.T) {
	input := "1E (hex) files"
	expected := "30 files"

	result := ProcessText(input)

	if result != expected {
		t.Errorf("Expected %q but got %q", expected, result)
	}
}
