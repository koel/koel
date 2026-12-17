package subsonicapi

import (
	"bytes"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"encoding/xml"

	"go.laravel.com/web"
)

const (
	rootElement = "subsonic-response"

	// textKey is the key whose value is an element's text.
	textKey = "value"
)

// elementsWithoutAttributes are the ones that Subsonic's schema gives child elements instead.
var elementsWithoutAttributes = map[string]bool{"albumInfo": true, "artistInfo": true, "artistInfo2": true}

type element struct {
	start    xml.StartElement
	text     string
	children []element
}

// renderXML turns the fields that are scalars into attributes, and gives each item of a list an element of its own.
func renderXML(answer envelope) *web.Response {
	body, err := marshalXML(rootElement, answer)
	if err != nil {
		return web.Fail(err)
	}

	return web.Text(string(body)).WithHeader("Content-Type", "application/xml")
}

func marshalXML(name string, value any) ([]byte, error) {
	source, err := json.Marshal(value, jsontext.AllowInvalidUTF8(true))
	if err != nil {
		return nil, err
	}

	root, err := readElement(jsontext.NewDecoder(bytes.NewReader(source)), name)
	if err != nil {
		return nil, err
	}

	var body bytes.Buffer
	body.WriteString(`<?xml version="1.0" encoding="UTF-8"?>`)
	encoder := xml.NewEncoder(&body)
	if err := root.encode(encoder); err != nil {
		return nil, err
	}

	if err := encoder.Close(); err != nil {
		return nil, err
	}

	return body.Bytes(), nil
}

func readElement(decoder *jsontext.Decoder, name string) (element, error) {
	current := element{start: xml.StartElement{Name: xml.Name{Local: name}}}

	token, err := decoder.ReadToken()
	if token.Kind() != jsontext.KindBeginObject || err != nil {
		current.text = token.String()

		return current, err
	}

	for decoder.PeekKind() != jsontext.KindEndObject {
		key, err := decoder.ReadToken()
		if err != nil {
			return current, err
		}

		if err := current.readField(decoder, key.String()); err != nil {
			return current, err
		}
	}

	_, err = decoder.ReadToken()

	return current, err
}

func (current *element) readField(decoder *jsontext.Decoder, key string) error {
	kind := decoder.PeekKind()
	if kind == jsontext.KindBeginArray {
		return current.readList(decoder, key)
	}

	child, err := readElement(decoder, key)
	if err != nil {
		return err
	}

	switch {
	case key == textKey:
		current.text = child.text
	case kind != jsontext.KindBeginObject && !elementsWithoutAttributes[current.start.Name.Local]:
		current.start.Attr = append(current.start.Attr, xml.Attr{Name: child.start.Name, Value: child.text})
	default:
		current.children = append(current.children, child)
	}

	return nil
}

func (current *element) readList(decoder *jsontext.Decoder, key string) error {
	if _, err := decoder.ReadToken(); err != nil {
		return err
	}

	for decoder.PeekKind() != jsontext.KindEndArray {
		child, err := readElement(decoder, key)
		if err != nil {
			return err
		}
		current.children = append(current.children, child)
	}

	_, err := decoder.ReadToken()

	return err
}

func (current element) encode(encoder *xml.Encoder) error {
	if err := encoder.EncodeToken(current.start); err != nil {
		return err
	}

	if err := encoder.EncodeToken(xml.CharData(current.text)); err != nil {
		return err
	}

	for _, child := range current.children {
		if err := child.encode(encoder); err != nil {
			return err
		}
	}

	return encoder.EncodeToken(current.start.End())
}
