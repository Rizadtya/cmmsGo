// Package likes builds safe SQL LIKE patterns from user input.
package likes

import "strings"

var escaper = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

// Escape makes %, _ and \ match themselves in a LIKE pattern.
func Escape(s string) string { return escaper.Replace(s) }
