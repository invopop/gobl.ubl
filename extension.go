package ubl

import (
	"bytes"
	"encoding/xml"
	"errors"
	"io"
	"maps"
	"slices"

	"github.com/invopop/xmlctx"
)

// ErrNoExtensionContent is returned when an extension has no content to
// decode.
var ErrNoExtensionContent = errors.New("no extension content")

// xmlnsPrefix is the prefix of namespace declarations. The decoder gives it
// as the space of an attribute that declares a prefix, and as the name of the
// attribute that declares the default namespace.
const xmlnsPrefix = "xmlns"

// rootNamespaces are the standard declarations of an invoice root, by prefix.
var rootNamespaces = map[string]string{
	"cac":  NamespaceCAC,
	"cbc":  NamespaceCBC,
	"qdt":  NamespaceQDT,
	"udt":  NamespaceUDT,
	"ccts": NamespaceCCTS,
	"xsi":  NamespaceXSI,
	"ext":  NamespaceEXT,
}

// Extensions wraps a list of UBL extensions.
type Extensions struct {
	Extension []Extension `xml:"ext:UBLExtension"`
}

// Extension represents a single UBL extension.
type Extension struct {
	ExtensionURI     *string           `xml:"ext:ExtensionURI"`
	ExtensionContent *ExtensionContent `xml:"ext:ExtensionContent"`
}

// ExtensionContent is the content of a UBL extension: one element of any
// kind. It is carried without being interpreted. Use NewExtensionContent to
// make one from a value, and Decode to read it into a type.
type ExtensionContent struct {
	// XML is the content as written inside ext:ExtensionContent.
	//
	// When decoded from a document, it is the source bytes with one change:
	// each top level element also declares the namespaces in scope that it
	// does not declare itself, other than the standard ones an invoice root
	// is always written with. The content then means the same under any
	// invoice it is written in, and a prefix used inside a text value, such
	// as an XPath, still resolves.
	XML []byte
}

// NewExtensionContent writes the value as the content of an extension. The
// value must name its element with an XMLName field, and declare every prefix
// it writes that an invoice root is not always written with.
func NewExtensionContent(value any) (*ExtensionContent, error) {
	data, err := xml.Marshal(value)
	if err != nil {
		return nil, err
	}
	return &ExtensionContent{XML: data}, nil
}

// Decode decodes the element of the content into v, which must be a
// pointer. The ns maps the prefixes of v's xml tags to their namespaces, and
// stands for any of them the content uses without declaring, as content made
// from a value may. It returns ErrNoExtensionContent when the content has no
// element.
func (ec *ExtensionContent) Decode(v any, ns map[string]string) error {
	if ec == nil {
		return ErrNoExtensionContent
	}
	scope := maps.Clone(rootNamespaces)
	maps.Copy(scope, ns)
	data, found, err := declareScope(ec.XML, scope)
	if err != nil {
		return err
	}
	if !found {
		return ErrNoExtensionContent
	}
	return xmlctx.Unmarshal(data, v, xmlctx.WithNamespaces(ns))
}

type extensionXML struct {
	XML []byte `xml:",innerxml"`
}

// MarshalXML writes the content as it is.
func (ec ExtensionContent) MarshalXML(e *xml.Encoder, start xml.StartElement) error {
	start.Attr = nil
	return e.EncodeElement(extensionXML(ec), start)
}

// UnmarshalXMLScope keeps the content, declaring on it the namespaces in scope
// in the document. The xmlctx decoder that Decode uses calls it.
func (ec *ExtensionContent) UnmarshalXMLScope(d *xml.Decoder, start xml.StartElement, scope map[string]string) error {
	if _, ok := scope[""]; !ok {
		// unprefixed content is in no namespace, whatever the root that
		// is written around it
		scope[""] = ""
	}
	// the root is written with the standard declarations, so the content
	// needs only the others
	for p, uri := range scope {
		if rootDeclares(p, uri) {
			delete(scope, p)
		}
	}
	return ec.unmarshal(d, start, scope)
}

// rootDeclares reports whether an invoice root is always written with the
// declaration.
func rootDeclares(prefix, uri string) bool {
	if prefix == "" {
		return uri == NamespaceUBLInvoice || uri == NamespaceUBLCreditNote
	}
	return rootNamespaces[prefix] == uri
}

// UnmarshalXML keeps the content, declaring on it the namespaces of the
// element. Any declared above it are not known.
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

// declareScope adds to the start tag of each top level element in data the
// declarations of scope that the element does not make itself. Everything
// else is kept as it is. It also reports whether data has an element.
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
				// the declarations go right after the element's name
				name := t.Name.Local
				if t.Name.Space != "" {
					name = t.Name.Space + ":" + name
				}
				at += len("<") + len(name)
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

// writeDeclarations writes the declarations of ns, sorted by prefix, leaving
// out the prefixes in skip.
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

// declared returns the namespace declarations among the attributes, by
// prefix, with "" for the default namespace.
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
