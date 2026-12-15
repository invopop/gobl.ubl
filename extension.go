package ubl

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"maps"
	"reflect"
	"slices"
	"strings"

	"github.com/invopop/xmlctx"
)

// ErrNoExtensionContent is returned when an extension has no content.
var ErrNoExtensionContent = errors.New("no extension content")

// ErrUnknownPrefix is returned by Decode when the prefix of the type's
// element is not mapped.
var ErrUnknownPrefix = errors.New("unknown prefix")

// ErrOtherElement is returned by Decode when the content is not the type's
// element.
var ErrOtherElement = errors.New("extension content is another element")

// xmlnsPrefix is the prefix of namespace declarations.
const xmlnsPrefix = "xmlns"

// Extensions wraps a list of UBL extensions.
type Extensions struct {
	Extension []Extension `xml:"ext:UBLExtension"`
}

// Extension represents a single UBL extension.
type Extension struct {
	ExtensionURI     *string           `xml:"ext:ExtensionURI"`
	ExtensionContent *ExtensionContent `xml:"ext:ExtensionContent"`
}

// ExtensionContent holds the content of a UBL extension, one element of any
// kind, as XML. Build it with NewExtensionContent and read it with Decode.
type ExtensionContent struct {
	// XML is the content's source bytes. Decoding declares on each top-level
	// element the namespaces in scope that the root does not always declare.
	XML []byte
	// built marks content made by NewExtensionContent, which encoding lays
	// out with the document. Other content is written as it is.
	built bool
}

// NewExtensionContent marshals value, which needs an XMLName field and must
// declare its non-standard prefixes. Encoding lays the content out with the
// document, also after XML is replaced. To have bytes written as they are, as
// signed content needs, make the content with XML instead.
func NewExtensionContent(value any) (*ExtensionContent, error) {
	data, err := xml.Marshal(value)
	if err != nil {
		return nil, err
	}
	return &ExtensionContent{XML: data, built: true}, nil
}

// Decode reads the content into v, a pointer. ns maps the non-standard
// prefixes of v's tags. It returns ErrUnknownPrefix, ErrOtherElement or
// ErrNoExtensionContent when v's element is unmapped, different or missing.
func (ec *ExtensionContent) Decode(v any, ns map[string]string) error {
	scope := maps.Clone(rootNamespaces)
	maps.Copy(scope, ns)
	want, err := elementName(v, scope)
	if err != nil {
		return err
	}
	if ec == nil {
		return ErrNoExtensionContent
	}
	data, found, err := declareScope(ec.XML, scope)
	if err != nil {
		return err
	}
	if !found {
		return ErrNoExtensionContent
	}
	if want.Local != "" {
		got, err := firstElement(data)
		if err != nil {
			return err
		}
		if got != want {
			return fmt.Errorf("%w: got %s in %q, want %s in %q", ErrOtherElement, got.Local, got.Space, want.Local, want.Space)
		}
	}
	return xmlctx.Unmarshal(data, v, xmlctx.WithNamespaces(scope))
}

// elementName resolves v's prefixed XMLName tag with ns, or returns an empty
// name.
func elementName(v any, ns map[string]string) (xml.Name, error) {
	t := reflect.TypeOf(v)
	for t != nil && t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if t == nil || t.Kind() != reflect.Struct {
		return xml.Name{}, nil
	}
	f, ok := t.FieldByName("XMLName")
	if !ok || f.Type != reflect.TypeOf(xml.Name{}) {
		return xml.Name{}, nil
	}
	tag, _, _ := strings.Cut(f.Tag.Get("xml"), ",")
	prefix, local, ok := strings.Cut(tag, ":")
	if !ok {
		return xml.Name{}, nil
	}
	uri, known := ns[prefix]
	if !known {
		return xml.Name{}, fmt.Errorf("%w %q in the XMLName tag of %s", ErrUnknownPrefix, prefix, t)
	}
	return xml.Name{Space: uri, Local: local}, nil
}

// firstElement returns the name of the first element in data.
func firstElement(data []byte) (xml.Name, error) {
	d := xml.NewDecoder(bytes.NewReader(data))
	for {
		tok, err := d.Token()
		if err != nil {
			return xml.Name{}, err
		}
		if start, ok := tok.(xml.StartElement); ok {
			return start.Name, nil
		}
	}
}

type extensionXML struct {
	XML []byte `xml:",innerxml"`
}

// MarshalXML writes built content token by token through e, so it follows
// e's indentation, and any other content as it is.
func (ec ExtensionContent) MarshalXML(e *xml.Encoder, start xml.StartElement) error {
	start.Attr = nil
	if !ec.built {
		return e.EncodeElement(extensionXML{XML: ec.XML}, start)
	}
	if err := e.EncodeToken(start); err != nil {
		return err
	}
	d := xml.NewDecoder(bytes.NewReader(ec.XML))
	for {
		tok, err := d.RawToken()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		if err := e.EncodeToken(prefixed(tok)); err != nil {
			return err
		}
	}
	return e.EncodeToken(start.End())
}

// prefixed puts a raw token's prefixes back into its names, since e reads a
// name's Space as a namespace URI.
func prefixed(tok xml.Token) xml.Token {
	switch t := tok.(type) {
	case xml.StartElement:
		t.Name = xml.Name{Local: prefixedName(t.Name)}
		for i := range t.Attr {
			t.Attr[i].Name = xml.Name{Local: prefixedName(t.Attr[i].Name)}
		}
		return t
	case xml.EndElement:
		t.Name = xml.Name{Local: prefixedName(t.Name)}
		return t
	}
	return tok
}

// prefixedName returns a raw name as prefix:local.
func prefixedName(n xml.Name) string {
	if n.Space == "" {
		return n.Local
	}
	return n.Space + ":" + n.Local
}

// UnmarshalXMLScope keeps the content with the declarations in scope that it
// needs. xmlctx calls it.
func (ec *ExtensionContent) UnmarshalXMLScope(d *xml.Decoder, start xml.StartElement, scope map[string]string) error {
	if _, ok := scope[""]; !ok {
		scope[""] = "" // keep unprefixed content in no namespace
	}
	for p, uri := range scope {
		if rootDeclares(p, uri) {
			delete(scope, p)
		}
	}
	return ec.unmarshal(d, start, scope)
}

// rootDeclares reports whether an invoice root always has the declaration.
func rootDeclares(prefix, uri string) bool {
	if prefix == "" {
		return uri == NamespaceUBLInvoice || uri == NamespaceUBLCreditNote
	}
	return rootNamespaces[prefix] == uri
}

// UnmarshalXML keeps the content with the element's own declarations only.
func (ec *ExtensionContent) UnmarshalXML(d *xml.Decoder, start xml.StartElement) error {
	return ec.unmarshal(d, start, declared(start.Attr))
}

func (ec *ExtensionContent) unmarshal(d *xml.Decoder, start xml.StartElement, scope map[string]string) error {
	var src extensionXML
	if err := d.DecodeElement(&src, &start); err != nil {
		return err
	}
	data, _, err := declareScope(src.XML, scope)
	if err != nil {
		return err
	}
	*ec = ExtensionContent{XML: data}
	return nil
}

// declareScope adds the declarations of scope that each top-level element in
// data lacks, and reports whether data has an element.
func declareScope(data []byte, scope map[string]string) ([]byte, bool, error) {
	var out bytes.Buffer
	found := false
	d := xml.NewDecoder(bytes.NewReader(data))
	last, depth := 0, 0
	for {
		at := int(d.InputOffset())
		tok, err := d.RawToken()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, false, err
		}
		switch t := tok.(type) {
		case xml.StartElement:
			if depth == 0 {
				found = true
				// after the element's name
				at += len("<") + len(prefixedName(t.Name))
				out.Write(data[last:at])
				writeDeclarations(&out, scope, declared(t.Attr))
				last = at
			}
			depth++
		case xml.EndElement:
			depth--
		}
	}
	out.Write(data[last:])
	return out.Bytes(), found, nil
}

// writeDeclarations writes ns sorted by prefix, skipping the prefixes in skip.
func writeDeclarations(buf *bytes.Buffer, ns, skip map[string]string) {
	for _, p := range slices.Sorted(maps.Keys(ns)) {
		if _, ok := skip[p]; ok {
			continue
		}
		buf.WriteString(" " + xmlnsPrefix)
		if p != "" {
			buf.WriteString(":" + p)
		}
		buf.WriteString(`="`)
		_ = xml.EscapeText(buf, []byte(ns[p]))
		buf.WriteString(`"`)
	}
}

// declared returns the namespace declarations in attrs by prefix ("" for the
// default).
func declared(attrs []xml.Attr) map[string]string {
	ns := make(map[string]string)
	for _, a := range attrs {
		switch {
		case a.Name.Space == xmlnsPrefix:
			ns[a.Name.Local] = a.Value
		case a.Name.Space == "" && a.Name.Local == xmlnsPrefix:
			ns[""] = a.Value
		}
	}
	return ns
}

// AddExtension adds a new extension to the ubl invoice
func (ui *Invoice) AddExtension(extension *Extension) {
	if ui.Extensions == nil {
		ui.Extensions = &Extensions{}
	}
	ui.Extensions.Extension = append(ui.Extensions.Extension, *extension)
}
