package render

import (
	"io"

	"go.yaml.in/yaml/v3"
)

type YAML struct{}

func (YAML) ContentType() string {
	return "application/yaml; charset=utf-8"
}

func (YAML) WriteList(w io.Writer, _, _ string, items []Record) error {
	return encodeYAML(w, items)
}

func (YAML) WriteItem(w io.Writer, _ string, item Record) error {
	return encodeYAML(w, item)
}

func encodeYAML(w io.Writer, v any) error {
	enc := yaml.NewEncoder(w)
	enc.SetIndent(2)
	if err := enc.Encode(v); err != nil {
		return err
	}
	return enc.Close()
}
