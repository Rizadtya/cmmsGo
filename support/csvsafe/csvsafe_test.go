package csvsafe

import (
	"strings"
	"testing"
)

func TestCell(t *testing.T) {
	tests := []struct {
		name, in, want string
	}{
		{"plain", "Pompa air", "Pompa air"},
		{"empty", "", ""},
		{"only spaces", "   ", "   "},
		{"equals", "=1+1", "'=1+1"},
		{"plus", "+62812", "'+62812"},
		{"minus", "-5", "'-5"},
		{"at", "@SUM(A1)", "'@SUM(A1)"},
		{"tab", "\tcmd", "'\tcmd"},
		{"cr", "\rcmd", "'\rcmd"},
		{"leading spaces then equals", "  =1+1", "'  =1+1"},
		{"leading spaces then plus", " +1", "' +1"},
		{"leading spaces then safe", "  abc", "  abc"},
		{"space then tab", " \t=x", "' \t=x"},
		{"space then CR", " \r=x", "' \r=x"},
		{"dangerous char in the middle", "a=b+c-d@e", "a=b+c-d@e"},
		{"trailing dangerous char", "abc=", "abc="},
		{"newline first is not listed", "\n=1", "\n=1"},
		{"utf8 safe", "Genset Äöü 発電機", "Genset Äöü 発電機"},
		{"utf8 first rune", "発電機=1", "発電機=1"},
		{"utf8 after formula char", "=発電機", "'=発電機"},
		{"already quoted", "'=1+1", "'=1+1"},
		{"digit", "123", "123"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := Cell(tc.in); got != tc.want {
				t.Errorf("Cell(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

func FuzzCell(f *testing.F) {
	for _, seed := range []string{"", "=1", " +1", "\t@x", "'=x", "abc", "発電機", "  \r-1"} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, s string) {
		got := Cell(s)
		if got != s && got != "'"+s {
			t.Fatalf("Cell(%q) = %q, want input or quote-prefixed input", s, got)
		}
		trimmed := strings.TrimLeft(got, " ")
		if trimmed != "" && strings.ContainsRune("=+-@\t\r", rune(trimmed[0])) {
			t.Fatalf("Cell(%q) = %q still starts with a dangerous character", s, got)
		}
	})
}
