// Package render encodes records into the response formats supported by the API.
package render

import (
	"io"
	"maps"
	"slices"
)

type Record interface {
	CSVHeader() []string
	CSVRow() []string
}

type Format interface {
	ContentType() string
	WriteList(w io.Writer, name, itemName string, items []Record) error
	WriteItem(w io.Writer, name string, item Record) error
}

var formats = map[string]Format{
	"json": JSON{},
	"xml":  XML{},
	"csv":  CSV{},
	"yaml": YAML{},
}

func Lookup(name string) (Format, bool) {
	f, ok := formats[name]
	return f, ok
}

func Names() []string {
	return slices.Sorted(maps.Keys(formats))
}
