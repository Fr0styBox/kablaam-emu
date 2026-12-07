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
// RAM array is too long to read; a nested array (a frame buffer's rows)
// lists only its differing elements too, named by every index.
func Fields[T any](got, want T) string {
	g, w := reflect.ValueOf(got), reflect.ValueOf(want)
	var b strings.Builder
	for i := range g.NumField() {
		field := g.Type().Field(i)
		if !field.IsExported() || g.Field(i).Equal(w.Field(i)) {
			continue
		}
		if field.Type.Kind() == reflect.Array {
			arrayDiff(&b, field.Name, g.Field(i), w.Field(i))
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

// arrayDiff writes one line for each element of the arrays got and want that
// differs, descending into arrays of arrays. name carries the indices so far.
func arrayDiff(b *strings.Builder, name string, got, want reflect.Value) {
	for j := range got.Len() {
		ge, we := got.Index(j), want.Index(j)
		if ge.Equal(we) {
			continue
		}
		elem := fmt.Sprintf("%s[%#x]", name, j)
		if ge.Kind() == reflect.Array {
			arrayDiff(b, elem, ge, we)
			continue
		}
		fmt.Fprintf(b, "  %s: got %#x, want %#x\n", elem, ge, we)
	}
}
