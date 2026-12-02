package ubl

import (
	"bytes"
	"encoding/xml"
	"errors"
	"maps"
	"slices"

	"github.com/invopop/xmlctx"
)

// ErrNoExtensionContent is returned when an extension has no content to
// decode.
var ErrNoExtensionContent = errors.New("no extension content")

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
// kind, carried as XML without being interpreted. Use NewExtension to make an
// extension that holds a value, and DecodeExtension to read the content into
// a type.
type ExtensionContent struct {
	// Value is the content to write, made by a converter. It must name its
	// element with an XMLName field and declare the prefixes it writes,
	// other than the ones the invoice root declares. An element it writes
	// without a prefix is in the default namespace of that root. When set,
	// it is written instead of XML.
	Value any `xml:"-"`
	// XML is the content as written inside ext:ExtensionContent. Decoding
	// keeps the source bytes as they are.
	XML []byte `xml:",innerxml"`
	// Namespaces are the namespace declarations in scope at the content when
	// it was decoded, made on ext:ExtensionContent or on any element above
	// it, by prefix. The "" prefix is the default namespace, and an empty
	// value means there is none. Encoding declares them all again on
	// ext:ExtensionContent, so the prefixes in XML keep their meaning under
	// any root.
	Namespaces map[string]string `xml:"-"`
}

// extensionXML is how extension content is written: a value, or the bytes as
// they are.
type extensionXML struct {
	Value any    `xml:",any"`
	XML   []byte `xml:",innerxml"`
}

// NewExtension creates an extension that holds the value as its content. An
// empty uri leaves the extension without one.
func NewExtension(uri string, value any) *Extension {
	ext := &Extension{
		ExtensionContent: &ExtensionContent{Value: value},
	}
	if uri != "" {
		ext.ExtensionURI = &uri
	}
	return ext
}

// DecodeExtension decodes the element of the content into a new T. The ns
// maps the prefixes of T's xml tags to their namespaces. It also stands for
// any prefix the content uses that is not in its Namespaces, as a value may
// rely on the root for the standard ones. It returns
// ErrNoExtensionContent when the content has no element.
func DecodeExtension[T any](ec *ExtensionContent, ns map[string]string) (*T, error) {
	if ec == nil {
		return nil, ErrNoExtensionContent
	}
	// The content is read inside an element that declares its namespaces,
	// as its prefixes may have been declared above it.
	var buf bytes.Buffer
	start := xml.StartElement{
		Name: xml.Name{Local: "ExtensionContent"},
		Attr: declarations(ns, ec.Namespaces),
	}
	if err := xml.NewEncoder(&buf).EncodeElement(ec.xml(), start); err != nil {
		return nil, err
	}
	out := new(struct {
		Value *T `xml:",any"`
	})
	if err := xmlctx.Unmarshal(buf.Bytes(), out, xmlctx.WithNamespaces(ns)); err != nil {
		return nil, err
	}
	if out.Value == nil {
		return nil, ErrNoExtensionContent
	}
	return out.Value, nil
}

// MarshalXML writes the value, or else the bytes as they are, on an element
// that declares the namespaces of the content.
func (ec ExtensionContent) MarshalXML(e *xml.Encoder, start xml.StartElement) error {
	start.Attr = declarations(ec.Namespaces)
	return e.EncodeElement(ec.xml(), start)
}

// UnmarshalXMLScope keeps the source bytes of the content and the namespace
// declarations in scope at it. The xmlctx decoder that Decode uses calls it.
func (ec *ExtensionContent) UnmarshalXMLScope(d *xml.Decoder, start xml.StartElement, scope map[string]string) error {
	var src struct {
		XML []byte `xml:",innerxml"`
	}
	if err := d.DecodeElement(&src, &start); err != nil {
		return err
	}
	if _, ok := scope[""]; !ok {
		// unprefixed content is in no namespace, and stays so under a root
		// that is written with a default one
		scope[""] = ""
	}
	*ec = ExtensionContent{XML: src.XML, Namespaces: scope}
	return nil
}

func (ec ExtensionContent) xml() extensionXML {
	if ec.Value != nil {
		return extensionXML{Value: ec.Value}
	}
	return extensionXML{XML: ec.XML}
}

// declarations returns the namespace declarations of the sets as attributes
// sorted by prefix. A set replaces the declarations of the ones before it.
func declarations(sets ...map[string]string) []xml.Attr {
	ns := make(map[string]string)
	for _, set := range sets {
		maps.Copy(ns, set)
	}
	attrs := make([]xml.Attr, 0, len(ns))
	for _, p := range slices.Sorted(maps.Keys(ns)) {
		name := "xmlns"
		if p != "" {
			name += ":" + p
		}
		attrs = append(attrs, xml.Attr{Name: xml.Name{Local: name}, Value: ns[p]})
	}
	return attrs
}

// AddExtension adds a new extension to the ubl invoice
func (ui *Invoice) AddExtension(extension *Extension) {
	if ui.Extensions == nil {
		ui.Extensions = &Extensions{}
	}
	ui.Extensions.Extension = append(ui.Extensions.Extension, *extension)
}
