package ubl_test

import (
	"encoding/xml"
	"strings"
	"testing"

	ubl "github.com/invopop/gobl.ubl"
	"github.com/invopop/xmldsig"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The types below stand for a converter's own extension types.

// documentSignatures is the content of a signature extension.
type documentSignatures struct {
	XMLName              xml.Name               `xml:"sig:UBLDocumentSignatures"`
	SIGNamespace         string                 `xml:"xmlns:sig,attr,omitempty"`
	SACNamespace         string                 `xml:"xmlns:sac,attr,omitempty"`
	SBCNamespace         string                 `xml:"xmlns:sbc,attr,omitempty"`
	SignatureInformation []signatureInformation `xml:"sac:SignatureInformation"`
}

type signatureInformation struct {
	ID                    string             `xml:"cbc:ID"`
	ReferencedSignatureID string             `xml:"sbc:ReferencedSignatureID"`
	Signature             *xmldsig.Signature `xml:"ds:Signature"`
}

// signatureNamespaces maps the prefixes of the signature types' xml tags.
var signatureNamespaces = map[string]string{
	"sig": ubl.NamespaceSIG,
	"sac": ubl.NamespaceSAC,
	"sbc": ubl.NamespaceSBC,
	"cbc": ubl.NamespaceCBC,
	"ds":  xmldsig.NamespaceDSig,
}

// testData is the content of a made-up extension.
type testData struct {
	XMLName   xml.Name `xml:"ex:Data"`
	Namespace string   `xml:"xmlns:ex,attr,omitempty"`
	Code      string   `xml:"ex:Code,omitempty"`
	Note      string   `xml:"cbc:Note,omitempty"`
}

const (
	testURI       = "urn:example:extension"
	testNamespace = "urn:example:ext"
)

var testNamespaces = map[string]string{"ex": testNamespace, "cbc": ubl.NamespaceCBC}

// testNames reads the element names of a made-up extension.
type testNames struct {
	XMLName  xml.Name `xml:"ex:Data"`
	Elements []struct {
		XMLName xml.Name
	} `xml:",any"`
}

// document is a root with the declarations of an exported invoice.
type document struct {
	XMLName    xml.Name        `xml:"Invoice"`
	UBL        string          `xml:"xmlns,attr"`
	CAC        string          `xml:"xmlns:cac,attr"`
	CBC        string          `xml:"xmlns:cbc,attr"`
	EXT        string          `xml:"xmlns:ext,attr"`
	Extensions *ubl.Extensions `xml:"ext:UBLExtensions"`
}

func encodeExtensions(t *testing.T, exts *ubl.Extensions, indent bool) string {
	t.Helper()
	doc := document{
		UBL:        ubl.NamespaceUBLInvoice,
		CAC:        ubl.NamespaceCAC,
		CBC:        ubl.NamespaceCBC,
		EXT:        ubl.NamespaceEXT,
		Extensions: exts,
	}
	var out []byte
	var err error
	if indent {
		out, err = xml.MarshalIndent(doc, "", "  ")
	} else {
		out, err = xml.Marshal(doc)
	}
	require.NoError(t, err)
	return string(out)
}

// extensionAt returns the extension of the invoice at index i.
func extensionAt(t *testing.T, inv *ubl.Invoice, i int) *ubl.Extension {
	t.Helper()
	require.NotNil(t, inv.Extensions)
	require.Greater(t, len(inv.Extensions.Extension), i)
	return &inv.Extensions.Extension[i]
}

func decodeInvoice(t *testing.T, data string) *ubl.Invoice {
	t.Helper()
	doc, err := ubl.Decode([]byte(data))
	require.NoError(t, err)
	inv, ok := doc.(*ubl.Invoice)
	require.True(t, ok)
	return inv
}

// invoiceXML returns an invoice with one extension. attrs go on the root,
// ext:UBLExtensions, ext:UBLExtension and ext:ExtensionContent.
func invoiceXML(content string, attrs ...string) string {
	at := func(i int) string {
		if i < len(attrs) && attrs[i] != "" {
			return " " + attrs[i]
		}
		return ""
	}
	return `<?xml version="1.0" encoding="UTF-8"?>` +
		`<Invoice xmlns="` + ubl.NamespaceUBLInvoice + `" xmlns:cac="` + ubl.NamespaceCAC +
		`" xmlns:cbc="` + ubl.NamespaceCBC + `" xmlns:ext="` + ubl.NamespaceEXT + `"` + at(0) + `>` +
		`<ext:UBLExtensions` + at(1) + `><ext:UBLExtension` + at(2) + `>` +
		`<ext:ExtensionURI>` + testURI + `</ext:ExtensionURI>` +
		`<ext:ExtensionContent` + at(3) + `>` + content + `</ext:ExtensionContent>` +
		`</ext:UBLExtension></ext:UBLExtensions><cbc:ID>INV-1</cbc:ID></Invoice>`
}

// assertExtensionPrefixes checks that every prefix in the document is
// declared.
func assertExtensionPrefixes(t *testing.T, data string) {
	t.Helper()
	d := xml.NewDecoder(strings.NewReader(data))
	for {
		tok, err := d.Token()
		if err != nil {
			require.ErrorContains(t, err, "EOF")
			return
		}
		start, ok := tok.(xml.StartElement)
		if !ok {
			continue
		}
		assert.Contains(t, start.Name.Space, ":", "element %s", start.Name.Local)
		for _, a := range start.Attr {
			if a.Name.Space != "" && a.Name.Space != "xmlns" {
				assert.Contains(t, a.Name.Space, ":", "attribute %s of %s", a.Name.Local, start.Name.Local)
			}
		}
	}
}

// newExtension makes an extension with the URI and value.
func newExtension(t *testing.T, uri string, value any) *ubl.Extension {
	t.Helper()
	content, err := ubl.NewExtensionContent(value)
	require.NoError(t, err)
	return &ubl.Extension{ExtensionURI: &uri, ExtensionContent: content}
}

// decodeContent decodes the content into a new T.
func decodeContent[T any](ec *ubl.ExtensionContent, ns map[string]string) (*T, error) {
	v := new(T)
	if err := ec.Decode(v, ns); err != nil {
		return nil, err
	}
	return v, nil
}

func TestNewExtensionContent(t *testing.T) {
	t.Run("value", func(t *testing.T) {
		ec, err := ubl.NewExtensionContent(&testData{Namespace: testNamespace, Code: "A1"})
		require.NoError(t, err)
		assert.Equal(t, `<ex:Data xmlns:ex="`+testNamespace+`"><ex:Code>A1</ex:Code></ex:Data>`, string(ec.XML))
	})
	t.Run("value that cannot be written", func(t *testing.T) {
		_, err := ubl.NewExtensionContent(make(chan int))
		assert.Error(t, err)
	})
}

func TestAddExtension(t *testing.T) {
	t.Run("initializes nil Extensions", func(t *testing.T) {
		inv := &ubl.Invoice{}
		ext := newExtension(t, testURI, &testData{})
		inv.AddExtension(ext)

		require.NotNil(t, inv.Extensions)
		require.Len(t, inv.Extensions.Extension, 1)
		assert.Equal(t, *ext, inv.Extensions.Extension[0])
	})

	t.Run("appends to existing Extensions", func(t *testing.T) {
		uri := "urn:existing"
		inv := &ubl.Invoice{
			Extensions: &ubl.Extensions{Extension: []ubl.Extension{{ExtensionURI: &uri}}},
		}
		inv.AddExtension(newExtension(t, testURI, &testData{}))

		require.Len(t, inv.Extensions.Extension, 2)
		assert.Equal(t, "urn:existing", *inv.Extensions.Extension[0].ExtensionURI)
		assert.Equal(t, testURI, *inv.Extensions.Extension[1].ExtensionURI)
	})

	t.Run("stores a copy of the extension", func(t *testing.T) {
		inv := &ubl.Invoice{}
		ext := newExtension(t, testURI, &testData{})
		inv.AddExtension(ext)
		ext.ExtensionURI = nil

		require.NotNil(t, inv.Extensions.Extension[0].ExtensionURI,
			"AddExtension should copy the extension by value, decoupling later mutations")
	})
}

func TestExtensionXMLOmitsEmpty(t *testing.T) {
	out, err := xml.Marshal(ubl.Extension{})
	require.NoError(t, err)

	assert.NotContains(t, string(out), "<ext:ExtensionURI>")
	assert.NotContains(t, string(out), "<ext:ExtensionContent>")
}

// signatureXML is the signature as v0.99.0 writes it; signed documents need it.
const signatureXML = `<Extensions><ext:UBLExtension><ext:ExtensionURI>urn:oasis:names:specification:ubl:dsig:enveloped:xades</ext:ExtensionURI><ext:ExtensionContent><sig:UBLDocumentSignatures xmlns:sig="urn:oasis:names:specification:ubl:schema:xsd:CommonSignatureComponents-2" xmlns:sac="urn:oasis:names:specification:ubl:schema:xsd:SignatureAggregateComponents-2" xmlns:sbc="urn:oasis:names:specification:ubl:schema:xsd:SignatureBasicComponents-2"><sac:SignatureInformation><cbc:ID>urn:oasis:names:specification:ubl:signature:1</cbc:ID><sbc:ReferencedSignatureID>urn:oasis:names:specification:ubl:signature:Invoice</sbc:ReferencedSignatureID><ds:Signature xmlns:ds="http://www.w3.org/2000/09/xmldsig#" Id="signature"><ds:SignedInfo><ds:Reference URI=""><ds:DigestValue>ZGlnZXN0</ds:DigestValue></ds:Reference></ds:SignedInfo><ds:SignatureValue Id="">c2lnbmF0dXJl</ds:SignatureValue></ds:Signature></sac:SignatureInformation></sig:UBLDocumentSignatures></ext:ExtensionContent></ext:UBLExtension></Extensions>`

// signatureValue builds signature content with fixed values.
func signatureValue() *documentSignatures {
	return &documentSignatures{
		SIGNamespace: ubl.NamespaceSIG,
		SACNamespace: ubl.NamespaceSAC,
		SBCNamespace: ubl.NamespaceSBC,
		SignatureInformation: []signatureInformation{{
			ID:                    ubl.SignatureInformationID,
			ReferencedSignatureID: ubl.ReferenceSignatureID,
			Signature: &xmldsig.Signature{
				DSigNamespace: xmldsig.NamespaceDSig,
				ID:            "signature",
				SignedInfo: &xmldsig.SignedInfo{
					Reference: []*xmldsig.Reference{{URI: "", DigestValue: "ZGlnZXN0"}},
				},
				Value: &xmldsig.Value{Value: "c2lnbmF0dXJl"},
			},
		}},
	}
}

func TestSignatureExtensionXML(t *testing.T) {
	inv := new(ubl.Invoice)
	inv.AddExtension(newExtension(t, ubl.SignatureMethod, signatureValue()))
	out, err := xml.Marshal(inv.Extensions)
	require.NoError(t, err)
	assert.Equal(t, signatureXML, string(out))
}

func TestExtensionContentIndent(t *testing.T) {
	exts := &ubl.Extensions{Extension: []ubl.Extension{
		*newExtension(t, testURI, &testData{Namespace: testNamespace, Code: "A1", Note: "n"}),
	}}

	t.Run("built content follows the document's indentation", func(t *testing.T) {
		assert.Contains(t, encodeExtensions(t, exts, true), `
      <ext:ExtensionContent>
        <ex:Data xmlns:ex="urn:example:ext">
          <ex:Code>A1</ex:Code>
          <cbc:Note>n</cbc:Note>
        </ex:Data>
      </ext:ExtensionContent>`)
	})

	t.Run("compact output is unchanged", func(t *testing.T) {
		assert.Contains(t, encodeExtensions(t, exts, false),
			`<ext:ExtensionContent><ex:Data xmlns:ex="urn:example:ext"><ex:Code>A1</ex:Code><cbc:Note>n</cbc:Note></ex:Data></ext:ExtensionContent>`)
	})

	t.Run("a value changed after building is not written", func(t *testing.T) {
		data := &testData{Namespace: testNamespace, Code: "A1"}
		ext := newExtension(t, testURI, data)
		data.Code = "B2"
		out := encodeExtensions(t, &ubl.Extensions{Extension: []ubl.Extension{*ext}}, true)
		assert.Contains(t, out, `<ext:ExtensionContent><ex:Data xmlns:ex="urn:example:ext"><ex:Code>A1</ex:Code></ex:Data></ext:ExtensionContent>`)
	})

	t.Run("XML set after building is written", func(t *testing.T) {
		ext := newExtension(t, testURI, &testData{Namespace: testNamespace, Code: "A1"})
		ext.ExtensionContent.XML = []byte(`<ex:Data xmlns:ex="urn:example:ext"><ex:Code>B2</ex:Code></ex:Data>`)
		out := encodeExtensions(t, &ubl.Extensions{Extension: []ubl.Extension{*ext}}, true)
		assert.Contains(t, out, `<ext:ExtensionContent><ex:Data xmlns:ex="urn:example:ext"><ex:Code>B2</ex:Code></ex:Data></ext:ExtensionContent>`)
	})

	t.Run("content set as XML keeps its bytes", func(t *testing.T) {
		built := newExtension(t, ubl.SignatureMethod, signatureValue())
		ext := ubl.Extension{ExtensionURI: built.ExtensionURI, ExtensionContent: &ubl.ExtensionContent{XML: built.ExtensionContent.XML}}
		out := encodeExtensions(t, &ubl.Extensions{Extension: []ubl.Extension{ext}}, true)
		assert.Contains(t, out, "<ext:ExtensionContent>"+string(built.ExtensionContent.XML)+"</ext:ExtensionContent>")
	})
}

// signatureDeclarations are signatureContent's non-standard declarations.
const signatureDeclarations = `xmlns:sig="` + ubl.NamespaceSIG + `" xmlns:sac="` + ubl.NamespaceSAC +
	`" xmlns:sbc="` + ubl.NamespaceSBC + `" xmlns:ds="` + xmldsig.NamespaceDSig + `"`

// signatureContent has two information blocks, cbc from the root and ext in
// a text value.
func signatureContent(attrs string) string {
	if attrs != "" {
		attrs = " " + attrs
	}
	return `
      <sig:UBLDocumentSignatures` + attrs + `>
        <!-- stamp -->
        <sac:SignatureInformation>
          <cbc:ID>urn:oasis:names:specification:ubl:signature:1</cbc:ID>
          <sbc:ReferencedSignatureID>urn:oasis:names:specification:ubl:signature:Invoice</sbc:ReferencedSignatureID>
          <ds:Signature Id="signature"><ds:SignedInfo><ds:Reference URI=""><ds:Transforms><ds:Transform Algorithm="http://www.w3.org/TR/1999/REC-xpath-19991116"><ds:XPath>not(//ancestor-or-self::ext:UBLExtensions)</ds:XPath></ds:Transform></ds:Transforms><ds:DigestValue>ZGlnZXN0</ds:DigestValue></ds:Reference></ds:SignedInfo><ds:SignatureValue>c2lnbmF0dXJl</ds:SignatureValue></ds:Signature>
        </sac:SignatureInformation>
        <sac:SignatureInformation><cbc:ID>second</cbc:ID></sac:SignatureInformation>
      </sig:UBLDocumentSignatures>
    `
}

// sortedSignatureDeclarations are signatureDeclarations as decoding adds them.
const sortedSignatureDeclarations = `xmlns:ds="` + xmldsig.NamespaceDSig + `" xmlns:sac="` + ubl.NamespaceSAC +
	`" xmlns:sbc="` + ubl.NamespaceSBC + `" xmlns:sig="` + ubl.NamespaceSIG + `"`

// signaturePlacements lists where the signature's prefixes may be declared,
// with the content as decoded.
var signaturePlacements = []struct {
	name    string
	content string
	attrs   []string
	decoded string
}{
	{
		name:    "on the content",
		content: signatureContent(signatureDeclarations),
		decoded: signatureContent(signatureDeclarations),
	},
	{
		name:    "on the root",
		content: signatureContent(""),
		attrs:   []string{signatureDeclarations},
		decoded: signatureContent(sortedSignatureDeclarations),
	},
	{
		name:    "on ext:UBLExtensions",
		content: signatureContent(""),
		attrs:   []string{"", signatureDeclarations},
		decoded: signatureContent(sortedSignatureDeclarations),
	},
	{
		name:    "on ext:UBLExtension",
		content: signatureContent(""),
		attrs:   []string{"", "", signatureDeclarations},
		decoded: signatureContent(sortedSignatureDeclarations),
	},
	{
		name:    "on ext:ExtensionContent",
		content: signatureContent(""),
		attrs:   []string{"", "", "", signatureDeclarations},
		decoded: signatureContent(sortedSignatureDeclarations),
	},
}

func assertSignature(t *testing.T, ec *ubl.ExtensionContent) {
	t.Helper()
	sigs, err := decodeContent[documentSignatures](ec, signatureNamespaces)
	require.NoError(t, err)
	assert.Equal(t, xml.Name{Space: ubl.NamespaceSIG, Local: "UBLDocumentSignatures"}, sigs.XMLName)
	require.Len(t, sigs.SignatureInformation, 2)
	info := sigs.SignatureInformation[0]
	assert.Equal(t, ubl.SignatureInformationID, info.ID)
	assert.Equal(t, ubl.ReferenceSignatureID, info.ReferencedSignatureID)
	require.NotNil(t, info.Signature)
	assert.Equal(t, "ZGlnZXN0", info.Signature.SignedInfo.Reference[0].DigestValue)
	assert.Equal(t, "c2lnbmF0dXJl", info.Signature.Value.Value)
	assert.Equal(t, "second", sigs.SignatureInformation[1].ID)
}

func TestExtensionContentDecodeSignature(t *testing.T) {
	for _, p := range signaturePlacements {
		t.Run("prefixes declared "+p.name, func(t *testing.T) {
			inv := decodeInvoice(t, invoiceXML(p.content, p.attrs...))
			ext := extensionAt(t, inv, 0)
			assert.Equal(t, p.decoded, string(ext.ExtensionContent.XML))
			assertSignature(t, ext.ExtensionContent)
		})
	}

	t.Run("another prefix for a root namespace", func(t *testing.T) {
		content := strings.ReplaceAll(signatureContent(signatureDeclarations), "cbc:", "b:")
		inv := decodeInvoice(t, invoiceXML(content, `xmlns:b="`+ubl.NamespaceCBC+`"`))
		ext := extensionAt(t, inv, 0)
		assertSignature(t, ext.ExtensionContent)
		assert.Contains(t, string(ext.ExtensionContent.XML), `xmlns:b="`+ubl.NamespaceCBC+`"`)

		out := encodeExtensions(t, inv.Extensions, false)
		assertExtensionPrefixes(t, out)
		assertSignature(t, extensionAt(t, decodeInvoice(t, out), 0).ExtensionContent)
	})
}

func TestExtensionContentRoundTrip(t *testing.T) {
	for _, p := range signaturePlacements {
		for _, indent := range []bool{false, true} {
			name := "prefixes declared " + p.name
			if indent {
				name += ", indented"
			}
			t.Run(name, func(t *testing.T) {
				inv := decodeInvoice(t, invoiceXML(p.content, p.attrs...))

				out := encodeExtensions(t, inv.Extensions, indent)
				assert.Contains(t, out, `<ext:ExtensionContent>`+p.decoded+`</ext:ExtensionContent>`, "content written as decoded")
				assertExtensionPrefixes(t, out)

				again := decodeInvoice(t, out)
				ext := extensionAt(t, again, 0)
				assert.Equal(t, p.decoded, string(ext.ExtensionContent.XML), "nothing more to declare")
				assertSignature(t, ext.ExtensionContent)
				assert.Equal(t, out, encodeExtensions(t, again.Extensions, indent), "stable after one round")
			})
		}
	}
}

func TestExtensionContentSourceBytes(t *testing.T) {
	// invoiceXML's root declares only standard prefixes
	tests := map[string]string{
		"element":                `<a:x xmlns:a="urn:example:a"><a:y>1</a:y></a:x>`,
		"comment":                `<!-- a note --><a:x xmlns:a="urn:example:a"/>`,
		"processing instruction": `<?target data?><a:x xmlns:a="urn:example:a"/>`,
		"cdata":                  `<a:x xmlns:a="urn:example:a"><![CDATA[1 < 2 & 3]]></a:x>`,
		"two elements":           `<a:x xmlns:a="urn:example:a"/><b:y xmlns:b="urn:example:b"/>`,
		"text around":            `before<a:x xmlns:a="urn:example:a"/>after`,
		"text only":              `just text`,
		"prefix in a value":      `<a:x xmlns:a="urn:example:a" xmlns:xsi="` + ubl.NamespaceXSI + `" xsi:type="a:T">cbc:ID</a:x>`,
		"no namespace":           `<x xmlns=""><y/></x>`,
		"default namespace":      `<Custom><Tag>1</Tag></Custom>`,
		"references":             `<a:x xmlns:a="urn:example:a" v="&quot;&#x9;">&amp;&#10;&lt;&#39;</a:x>`,
		"whitespace":             "\n      <a:x xmlns:a=\"urn:example:a\">\n\t<a:y> 1 </a:y>\r\n</a:x>\n    ",
		"whitespace only":        "\n    ",
		"empty":                  ``,
	}
	for name, content := range tests {
		for _, indent := range []bool{false, true} {
			name := name
			if indent {
				name += ", indented"
			}
			t.Run(name, func(t *testing.T) {
				inv := decodeInvoice(t, invoiceXML(content))
				ext := extensionAt(t, inv, 0)
				assert.Equal(t, content, string(ext.ExtensionContent.XML))

				out := encodeExtensions(t, inv.Extensions, indent)
				assert.Contains(t, out, `<ext:ExtensionContent>`+content+`</ext:ExtensionContent>`)

				again := decodeInvoice(t, out)
				assert.Equal(t, content, string(extensionAt(t, again, 0).ExtensionContent.XML))
				assert.Equal(t, out, encodeExtensions(t, again.Extensions, indent))
			})
		}
	}

	t.Run("empty element", func(t *testing.T) {
		data := strings.Replace(invoiceXML(""), `<ext:ExtensionContent></ext:ExtensionContent>`, `<ext:ExtensionContent/>`, 1)
		inv := decodeInvoice(t, data)
		ec := extensionAt(t, inv, 0).ExtensionContent
		require.NotNil(t, ec)
		assert.Empty(t, ec.XML)
	})

	t.Run("each extension keeps its own scope", func(t *testing.T) {
		data := `<Invoice xmlns="` + ubl.NamespaceUBLInvoice + `" xmlns:cbc="` + ubl.NamespaceCBC + `" xmlns:ext="` + ubl.NamespaceEXT + `">` +
			`<cbc:ID>INV-1</cbc:ID>` +
			`<ext:UBLExtensions>` +
			`<ext:UBLExtension xmlns:ex="urn:example:first"><ext:ExtensionContent><ex:Data/></ext:ExtensionContent></ext:UBLExtension>` +
			`<ext:UBLExtension><ext:ExtensionURI>urn:example:none</ext:ExtensionURI></ext:UBLExtension>` +
			`<cbc:Note>not an extension</cbc:Note>` +
			`<ext:UBLExtension xmlns:ex="urn:example:third"><ext:ExtensionURI>` + testURI + `</ext:ExtensionURI><ext:ExtensionContent><ex:Data/></ext:ExtensionContent></ext:UBLExtension>` +
			`</ext:UBLExtensions></Invoice>`
		inv := decodeInvoice(t, data)
		require.Len(t, inv.Extensions.Extension, 3)
		assert.Nil(t, inv.Extensions.Extension[1].ExtensionContent)

		first, err := decodeContent[testData](extensionAt(t, inv, 0).ExtensionContent, map[string]string{"ex": "urn:example:first"})
		require.NoError(t, err)
		assert.Equal(t, "urn:example:first", first.XMLName.Space)
		third, err := decodeContent[testData](extensionAt(t, inv, 2).ExtensionContent, map[string]string{"ex": "urn:example:third"})
		require.NoError(t, err)
		assert.Equal(t, "urn:example:third", third.XMLName.Space)

		out := encodeExtensions(t, inv.Extensions, false)
		for _, ns := range []string{"urn:example:first", "urn:example:third"} {
			assert.Contains(t, out, `<ext:ExtensionContent><ex:Data xmlns:ex="`+ns+`"/></ext:ExtensionContent>`)
		}
	})

	t.Run("root with a prefix", func(t *testing.T) {
		// the encoder writes a default namespace, so the content gets xmlns=""
		data := `<ubl:Invoice xmlns:ubl="` + ubl.NamespaceUBLInvoice + `" xmlns:cbc="` + ubl.NamespaceCBC + `" xmlns:ext="` + ubl.NamespaceEXT + `">` +
			`<ext:UBLExtensions><ext:UBLExtension><ext:ExtensionContent><Custom/></ext:ExtensionContent></ext:UBLExtension></ext:UBLExtensions>` +
			`<cbc:ID>INV-1</cbc:ID></ubl:Invoice>`
		inv := decodeInvoice(t, data)
		out := encodeExtensions(t, inv.Extensions, false)
		assert.Contains(t, out, `<ext:ExtensionContent><Custom xmlns="" xmlns:ubl="`+ubl.NamespaceUBLInvoice+`"/></ext:ExtensionContent>`)
		assert.Equal(t, out, encodeExtensions(t, decodeInvoice(t, out).Extensions, false), "stable after one round")
	})

	t.Run("standard prefix bound to another namespace", func(t *testing.T) {
		// a standard prefix bound to another namespace stays on the content
		content := `<cbc:x/>`
		inv := decodeInvoice(t, invoiceXML(content, "", "", `xmlns:cbc="urn:example:not-cbc"`))
		assert.Equal(t, `<cbc:x xmlns:cbc="urn:example:not-cbc"/>`, string(extensionAt(t, inv, 0).ExtensionContent.XML))
	})

	t.Run("malformed content", func(t *testing.T) {
		_, err := ubl.Decode([]byte(invoiceXML(`<a></b>`)))
		assert.Error(t, err)
	})

	t.Run("decoded on its own", func(t *testing.T) {
		// only the declarations of the element itself are known
		ec := new(ubl.ExtensionContent)
		require.NoError(t, xml.Unmarshal([]byte(`<ExtensionContent xmlns:ex="`+testNamespace+`"><ex:Data/></ExtensionContent>`), ec))
		assert.Equal(t, `<ex:Data xmlns:ex="`+testNamespace+`"/>`, string(ec.XML))

		require.NoError(t, xml.Unmarshal([]byte(`<ExtensionContent/>`), ec))
		assert.Empty(t, ec.XML, "decoding again replaces the content")
	})
}

func TestExtensionContentXML(t *testing.T) {
	t.Run("value", func(t *testing.T) {
		ext := newExtension(t, testURI, &testData{Namespace: testNamespace, Code: "A1"})
		out, err := xml.Marshal(ext)
		require.NoError(t, err)
		assert.Equal(t, `<Extension><ext:ExtensionURI>`+testURI+`</ext:ExtensionURI>`+
			`<ext:ExtensionContent><ex:Data xmlns:ex="`+testNamespace+`"><ex:Code>A1</ex:Code></ex:Data></ext:ExtensionContent></Extension>`, string(out))
	})

	t.Run("bytes set by hand", func(t *testing.T) {
		ec := &ubl.ExtensionContent{XML: []byte(`<ex:Data xmlns:ex="` + testNamespace + `"><ex:Code>A1</ex:Code></ex:Data>`)}
		out, err := xml.Marshal(ec)
		require.NoError(t, err)
		assert.Equal(t, `<ExtensionContent>`+string(ec.XML)+`</ExtensionContent>`, string(out))
	})
}

func TestExtensionContentDecode(t *testing.T) {
	t.Run("no content", func(t *testing.T) {
		_, err := decodeContent[testData](nil, testNamespaces)
		assert.ErrorIs(t, err, ubl.ErrNoExtensionContent)
	})

	t.Run("not a pointer", func(t *testing.T) {
		ec, err := ubl.NewExtensionContent(&testData{Namespace: testNamespace})
		require.NoError(t, err)
		assert.Error(t, ec.Decode(testData{}, testNamespaces))
	})

	t.Run("content with no element", func(t *testing.T) {
		for _, content := range []string{``, "\n  ", `<!-- nothing -->`, `text`} {
			inv := decodeInvoice(t, invoiceXML(content))
			_, err := decodeContent[testData](extensionAt(t, inv, 0).ExtensionContent, testNamespaces)
			assert.ErrorIs(t, err, ubl.ErrNoExtensionContent, "content %q", content)
		}
	})

	t.Run("bytes set by hand", func(t *testing.T) {
		ec := &ubl.ExtensionContent{XML: []byte(`<ex:Data xmlns:ex="` + testNamespace + `"><ex:Code>A1</ex:Code><cbc:Note>n</cbc:Note></ex:Data>`)}
		d, err := decodeContent[testData](ec, testNamespaces)
		require.NoError(t, err)
		assert.Equal(t, "A1", d.Code)
		assert.Equal(t, "n", d.Note, "cbc is a prefix of the root")
	})

	t.Run("a prefix of the root that the type does not name", func(t *testing.T) {
		ec := &ubl.ExtensionContent{XML: []byte(`<ex:Data xmlns:ex="` + testNamespace + `"><cbc:Note>n</cbc:Note></ex:Data>`)}
		d, err := decodeContent[testNames](ec, map[string]string{"ex": testNamespace})
		require.NoError(t, err)
		require.Len(t, d.Elements, 1)
		assert.Equal(t, xml.Name{Space: ubl.NamespaceCBC, Local: "Note"}, d.Elements[0].XMLName)
	})

	t.Run("bytes that leave out a prefix of the type", func(t *testing.T) {
		ec := &ubl.ExtensionContent{XML: []byte(`<ex:Data><ex:Code>A1</ex:Code></ex:Data>`)}
		d, err := decodeContent[testData](ec, testNamespaces)
		require.NoError(t, err)
		assert.Equal(t, "A1", d.Code)
	})

	t.Run("a standard prefix missing from ns", func(t *testing.T) {
		ec := &ubl.ExtensionContent{XML: []byte(`<ex:Data xmlns:ex="` + testNamespace + `"><ex:Code>A1</ex:Code><cbc:Note>n</cbc:Note></ex:Data>`)}
		d, err := decodeContent[testData](ec, map[string]string{"ex": testNamespace})
		require.NoError(t, err)
		assert.Equal(t, "n", d.Note)
	})

	t.Run("the prefix of the type's element missing from ns", func(t *testing.T) {
		ec := &ubl.ExtensionContent{XML: []byte(`<ex:Data xmlns:ex="` + testNamespace + `"><ex:Code>A1</ex:Code></ex:Data>`)}
		_, err := decodeContent[testData](ec, map[string]string{"cbc": ubl.NamespaceCBC})
		assert.ErrorIs(t, err, ubl.ErrUnknownPrefix)
		_, err = decodeContent[testData](nil, nil)
		assert.ErrorIs(t, err, ubl.ErrUnknownPrefix, "reported without content too")
	})

	t.Run("the type's element in another namespace", func(t *testing.T) {
		ec := &ubl.ExtensionContent{XML: []byte(`<ex:Data xmlns:ex="urn:example:other"><ex:Code>A1</ex:Code></ex:Data>`)}
		_, err := decodeContent[testData](ec, testNamespaces)
		assert.ErrorIs(t, err, ubl.ErrOtherElement)
	})

	t.Run("another element", func(t *testing.T) {
		ext := newExtension(t, ubl.SignatureMethod, &documentSignatures{SIGNamespace: ubl.NamespaceSIG})
		_, err := decodeContent[testData](ext.ExtensionContent, testNamespaces)
		assert.ErrorIs(t, err, ubl.ErrOtherElement)
	})

	t.Run("a type that does not name its element", func(t *testing.T) {
		ec := &ubl.ExtensionContent{XML: []byte(`<ex:Other xmlns:ex="` + testNamespace + `"><ex:Code>A1</ex:Code></ex:Other>`)}
		d, err := decodeContent[struct {
			Code string `xml:"ex:Code"`
		}](ec, testNamespaces)
		require.NoError(t, err)
		assert.Equal(t, "A1", d.Code)
	})

	t.Run("malformed bytes", func(t *testing.T) {
		ec := &ubl.ExtensionContent{XML: []byte(`<ex:Data>`)}
		_, err := decodeContent[testData](ec, testNamespaces)
		require.Error(t, err)
		assert.NotErrorIs(t, err, ubl.ErrNoExtensionContent)
	})

	t.Run("value", func(t *testing.T) {
		ext := newExtension(t, testURI, &testData{Namespace: testNamespace, Code: "A1", Note: "n"})
		d, err := decodeContent[testData](ext.ExtensionContent, testNamespaces)
		require.NoError(t, err)
		assert.Equal(t, "A1", d.Code)
		assert.Equal(t, "n", d.Note)
	})
}

// hrInvoice declares its extension prefixes on the root, like the HR samples.
const hrInvoice = `<Invoice xmlns="` + ubl.NamespaceUBLInvoice + `" xmlns:cac="` + ubl.NamespaceCAC + `" xmlns:cbc="` + ubl.NamespaceCBC +
	`" xmlns:ext="` + ubl.NamespaceEXT + `" xmlns:sig="` + ubl.NamespaceSIG + `" xmlns:sac="` + ubl.NamespaceSAC +
	`" xmlns:hrextac="urn:example:hr">` +
	`<ext:UBLExtensions>` +
	`<ext:UBLExtension><ext:ExtensionContent><hrextac:HRFISK20Data><hrextac:Flag>x</hrextac:Flag><cbc:Note>n</cbc:Note></hrextac:HRFISK20Data></ext:ExtensionContent></ext:UBLExtension>` +
	`<ext:UBLExtension><ext:ExtensionContent><sig:UBLDocumentSignatures><sac:SignatureInformation/></sig:UBLDocumentSignatures></ext:ExtensionContent></ext:UBLExtension>` +
	`</ext:UBLExtensions><cbc:ID>INV-1</cbc:ID></Invoice>`

func TestExtensionContentLoop(t *testing.T) {
	const moved = ` xmlns:hrextac="urn:example:hr" xmlns:sac="` + ubl.NamespaceSAC + `" xmlns:sig="` + ubl.NamespaceSIG + `"`
	inv := decodeInvoice(t, hrInvoice)
	assert.Equal(t, `<hrextac:HRFISK20Data`+moved+`><hrextac:Flag>x</hrextac:Flag><cbc:Note>n</cbc:Note></hrextac:HRFISK20Data>`,
		string(extensionAt(t, inv, 0).ExtensionContent.XML))
	assert.Equal(t, `<sig:UBLDocumentSignatures`+moved+`><sac:SignatureInformation/></sig:UBLDocumentSignatures>`,
		string(extensionAt(t, inv, 1).ExtensionContent.XML))

	first := encodeExtensions(t, inv.Extensions, false)
	assertExtensionPrefixes(t, first)
	doc := first
	for round := 2; round <= 4; round++ {
		again := decodeInvoice(t, doc)
		assert.Equal(t, inv.Extensions, again.Extensions, "round %d reads the same", round)
		doc = encodeExtensions(t, again.Extensions, false)
		assert.Equal(t, first, doc, "round %d writes the same", round)
	}
}
