package render

import (
	"encoding/csv"
	"io"
)

type CSV struct{}

func (CSV) ContentType() string {
	return "text/csv; charset=utf-8"
}

func (CSV) WriteList(w io.Writer, _, _ string, items []Record) error {
	if len(items) == 0 {
		return nil
	}
	rows := make([][]string, 0, len(items)+1)
	rows = append(rows, items[0].CSVHeader())
	for _, item := range items {
		rows = append(rows, item.CSVRow())
	}
	return csv.NewWriter(w).WriteAll(rows)
}

func (c CSV) WriteItem(w io.Writer, name string, item Record) error {
	return c.WriteList(w, name, name, []Record{item})
}
