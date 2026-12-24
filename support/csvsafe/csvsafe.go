// Package csvsafe neutralises text cells that a spreadsheet could execute as a formula.
package csvsafe

import "strings"

// Cell prefixes a single quote when the first character after leading spaces
// is one a spreadsheet treats as the start of a formula. The dangerous
// characters are all ASCII, so a byte check is safe for UTF-8 input.
func Cell(s string) string {
	t := strings.TrimLeft(s, " ")
	if t == "" {
		return s
	}
	switch t[0] {
	case '=', '+', '-', '@', '\t', '\r':
		return "'" + s
	}
	return s
}
