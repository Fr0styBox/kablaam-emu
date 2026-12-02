// Package testdiff formats the differences between two values for test
// failure messages. It is a test helper shared by the Core's test packages.
package testdiff

import (
	"fmt"
	"reflect"
	"strings"
)

// Fields lists the exported fields of two structs of the same type that differ.
func Fields[T any](got, want T) string {
	g, w := reflect.ValueOf(got), reflect.ValueOf(want)
	var b strings.Builder
	for i := range g.NumField() {
		field := g.Type().Field(i)
		if !field.IsExported() {
			continue
		}
		if !g.Field(i).Equal(w.Field(i)) {
			format := "  %s: got %#x, want %#x\n" // registers read best in hex
			if field.Type.Kind() == reflect.Bool {
				format = "  %s: got %v, want %v\n" // %x has no meaning for a bool
			}
			fmt.Fprintf(&b, format, field.Name, g.Field(i), w.Field(i))
		}
	}
	return b.String()
}
