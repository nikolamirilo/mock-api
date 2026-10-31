package render

import (
	"bytes"
	"strconv"
	"testing"
)

type book struct {
	ID    int    `json:"id" xml:"id" yaml:"id"`
	Title string `json:"title" xml:"title" yaml:"title"`
}

func (b book) CSVHeader() []string { return []string{"id", "title"} }
func (b book) CSVRow() []string    { return []string{strconv.Itoa(b.ID), b.Title} }

const xmlHeader = "<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n"

func TestWriteList(t *testing.T) {
	items := []Record{book{ID: 1, Title: "Go"}, book{ID: 2, Title: "A, B"}}

	tests := []struct {
		format string
		want   string
	}{
		{"json", "[\n  {\n    \"id\": 1,\n    \"title\": \"Go\"\n  },\n  {\n    \"id\": 2,\n    \"title\": \"A, B\"\n  }\n]\n"},
		{"xml", xmlHeader + "<books>\n  <book>\n    <id>1</id>\n    <title>Go</title>\n  </book>\n  <book>\n    <id>2</id>\n    <title>A, B</title>\n  </book>\n</books>"},
		{"csv", "id,title\n1,Go\n2,\"A, B\"\n"},
		{"yaml", "- id: 1\n  title: Go\n- id: 2\n  title: A, B\n"},
	}

	for _, tt := range tests {
		t.Run(tt.format, func(t *testing.T) {
			f, ok := Lookup(tt.format)
			if !ok {
				t.Fatalf("format %q not registered", tt.format)
			}
			var buf bytes.Buffer
			if err := f.WriteList(&buf, "books", "book", items); err != nil {
				t.Fatalf("WriteList: %v", err)
			}
			if got := buf.String(); got != tt.want {
				t.Errorf("got:\n%s\nwant:\n%s", got, tt.want)
			}
		})
	}
}

func TestWriteItem(t *testing.T) {
	item := book{ID: 1, Title: "Go"}

	tests := []struct {
		format string
		want   string
	}{
		{"json", "{\n  \"id\": 1,\n  \"title\": \"Go\"\n}\n"},
		{"xml", xmlHeader + "<book>\n  <id>1</id>\n  <title>Go</title>\n</book>"},
		{"csv", "id,title\n1,Go\n"},
		{"yaml", "id: 1\ntitle: Go\n"},
	}

	for _, tt := range tests {
		t.Run(tt.format, func(t *testing.T) {
			f, ok := Lookup(tt.format)
			if !ok {
				t.Fatalf("format %q not registered", tt.format)
			}
			var buf bytes.Buffer
			if err := f.WriteItem(&buf, "book", item); err != nil {
				t.Fatalf("WriteItem: %v", err)
			}
			if got := buf.String(); got != tt.want {
				t.Errorf("got:\n%s\nwant:\n%s", got, tt.want)
			}
		})
	}
}

func TestLookupUnknown(t *testing.T) {
	if _, ok := Lookup("toml"); ok {
		t.Error("expected unknown format to be rejected")
	}
}
