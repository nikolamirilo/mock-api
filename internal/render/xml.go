package render

import (
	"encoding/xml"
	"io"
)

type XML struct{}

func (XML) ContentType() string {
	return "application/xml; charset=utf-8"
}

func (XML) WriteList(w io.Writer, name, itemName string, items []Record) error {
	enc, err := newXMLEncoder(w)
	if err != nil {
		return err
	}
	root := element(name)
	if err := enc.EncodeToken(root); err != nil {
		return err
	}
	for _, item := range items {
		if err := enc.EncodeElement(item, element(itemName)); err != nil {
			return err
		}
	}
	if err := enc.EncodeToken(root.End()); err != nil {
		return err
	}
	return enc.Close()
}

func (XML) WriteItem(w io.Writer, name string, item Record) error {
	enc, err := newXMLEncoder(w)
	if err != nil {
		return err
	}
	if err := enc.EncodeElement(item, element(name)); err != nil {
		return err
	}
	return enc.Close()
}

func newXMLEncoder(w io.Writer) (*xml.Encoder, error) {
	if _, err := io.WriteString(w, xml.Header); err != nil {
		return nil, err
	}
	enc := xml.NewEncoder(w)
	enc.Indent("", "  ")
	return enc, nil
}

func element(name string) xml.StartElement {
	return xml.StartElement{Name: xml.Name{Local: name}}
}
