// Package testdiff formats the differences between two values for test
// failure messages. It is a test helper shared by the Core's test packages.
package testdiff

import (
	"fmt"
	"reflect"
	"strings"
)

// Fields lists the exported fields of two structs of the same type that differ.
// For an array field it lists only the elements that differ, since a whole
// RAM array is too long to read.
func Fields[T any](got, want T) string {
	g, w := reflect.ValueOf(got), reflect.ValueOf(want)
	var b strings.Builder
	for i := range g.NumField() {
		field := g.Type().Field(i)
		if !field.IsExported() || g.Field(i).Equal(w.Field(i)) {
			continue
		}
		if field.Type.Kind() == reflect.Array {
			for j := range g.Field(i).Len() {
				ge, we := g.Field(i).Index(j), w.Field(i).Index(j)
				if !ge.Equal(we) {
					fmt.Fprintf(&b, "  %s[%#x]: got %#x, want %#x\n", field.Name, j, ge, we)
				}
			}
			continue
		}
		format := "  %s: got %#x, want %#x\n" // registers read best in hex
		if field.Type.Kind() == reflect.Bool {
			format = "  %s: got %v, want %v\n" // %x has no meaning for a bool
		}
		fmt.Fprintf(&b, format, field.Name, g.Field(i), w.Field(i))
	}
	return b.String()
}
