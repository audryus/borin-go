package sanitize

import (
	"strings"
	"testing"
)

func TestStripCRLF(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"hello world", "hello world"},
		{"hello\rworld", "hello_world"},
		{"hello\nworld", "hello_world"},
		{"hello\tworld", "hello_world"},
		{"\r\n\t", "___"},
	}

	for _, tt := range tests {
		actual := stripCRLF(tt.input)
		if actual != tt.expected {
			t.Errorf("stripCRLF(%q) = %q; want %q", tt.input, actual, tt.expected)
		}
	}
}

func TestUUID(t *testing.T) {
	uuid := "123e4567-e89b-12d3-a456-426614174000"
	if actual := UUID(uuid); actual != uuid {
		t.Errorf("UUID(%q) = %q; want %q", uuid, actual, uuid)
	}

	longUUID := uuid + "extra"
	if actual := UUID(longUUID); actual != uuid {
		t.Errorf("UUID(%q) = %q; want %q", longUUID, actual, uuid)
	}
}

func TestLimitInput(t *testing.T) {
	tests := []struct {
		input    string
		maxLen   int
		expected string
	}{
		{"  hello  ", 10, "hello"},
		{"hello world", 5, "hello"},
		{"hello\nworld", 100, "hello_world"},
		{"", 5, ""},
		{"   ", 5, ""},
		{"😀😀😀", 2, "😀😀"},
	}

	for _, tt := range tests {
		actual := LimitInput(tt.input, tt.maxLen)
		if actual != tt.expected {
			t.Errorf("LimitInput(%q, %d) = %q; want %q", tt.input, tt.maxLen, actual, tt.expected)
		}
	}
}

func TestInput(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"  hello  ", "hello"},
		{"hello\nworld", "hello_world"},
		{"", ""},
	}

	for _, tt := range tests {
		actual := Input(tt.input)
		if actual != tt.expected {
			t.Errorf("Input(%q) = %q; want %q", tt.input, actual, tt.expected)
		}
	}
}

func TestLogValue(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"small", "small"},
		{strings.Repeat("a", 100), strings.Repeat("a", 100)},
		{strings.Repeat("a", 101), strings.Repeat("a", 100) + "…"},
		{"hello\nworld", "hello_world"},
		{strings.Repeat("😀", 101), strings.Repeat("😀", 100) + "…"},
	}

	for _, tt := range tests {
		actual := LogValue(tt.input)
		if actual != tt.expected {
			t.Errorf("LogValue(%q) = %q; want %q", tt.input, actual, tt.expected)
		}
	}
}
