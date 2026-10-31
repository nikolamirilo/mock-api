package render

import (
	"encoding/json"
	"io"
)

type JSON struct{}

func (JSON) ContentType() string {
	return "application/json; charset=utf-8"
}

func (JSON) WriteList(w io.Writer, _, _ string, items []Record) error {
	return encodeJSON(w, items)
}

func (JSON) WriteItem(w io.Writer, _ string, item Record) error {
	return encodeJSON(w, item)
}

func encodeJSON(w io.Writer, v any) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}
