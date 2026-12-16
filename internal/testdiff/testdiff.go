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
// lists only its differing elements too, named by every index. A nested
// struct lists only its differing fields, named by the path to them.
func Fields[T any](got, want T) string {
	var b strings.Builder
	structDiff(&b, "", reflect.ValueOf(got), reflect.ValueOf(want))
	return b.String()
}

// structDiff writes one line for each exported field of the structs got and
// want that differs. prefix carries the field path so far.
func structDiff(b *strings.Builder, prefix string, got, want reflect.Value) {
	for i := range got.NumField() {
		field := got.Type().Field(i)
		if !field.IsExported() || got.Field(i).Equal(want.Field(i)) {
			continue
		}
		valueDiff(b, prefix+field.Name, got.Field(i), want.Field(i))
	}
}

// arrayDiff writes one line for each element of the arrays got and want that
// differs, descending into arrays of arrays. name carries the indices so far.
func arrayDiff(b *strings.Builder, name string, got, want reflect.Value) {
	for j := range got.Len() {
		ge, we := got.Index(j), want.Index(j)
		if ge.Equal(we) {
			continue
		}
		valueDiff(b, fmt.Sprintf("%s[%#x]", name, j), ge, we)
	}
}

// valueDiff writes the difference between got and want, which differ, under
// name: element by element for an array, field by field for a struct.
func valueDiff(b *strings.Builder, name string, got, want reflect.Value) {
	switch got.Kind() {
	case reflect.Array:
		arrayDiff(b, name, got, want)
	case reflect.Struct:
		structDiff(b, name+".", got, want)
	case reflect.Bool:
		fmt.Fprintf(b, "  %s: got %v, want %v\n", name, got, want) // %x has no meaning for a bool
	default:
		fmt.Fprintf(b, "  %s: got %#x, want %#x\n", name, got, want) // registers read best in hex
	}
}
