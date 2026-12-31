package ubl

import (
	"encoding/xml"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// plainInvoice is Invoice without MarshalXML, written in the order of its fields.
type plainInvoice Invoice

// TestCreditNoteFields checks that creditNote declares the same fields as Invoice.
func TestCreditNoteFields(t *testing.T) {
	assert.ElementsMatch(t, declaredFields(Invoice{}), declaredFields(creditNote{}))
}

// TestNewCreditNote checks that every field is copied into the one of the same name.
func TestNewCreditNote(t *testing.T) {
	ui := filledInvoice("CreditNote")
	from := reflect.ValueOf(ui).Elem()
	to := reflect.ValueOf(newCreditNote(ui)).Elem()

	for i := range from.NumField() {
		name := from.Type().Field(i).Name
		require.False(t, from.Field(i).IsZero(), name)
		assert.Equal(t, from.Field(i).Interface(), to.FieldByName(name).Interface(), name)
	}
}

// TestSchemaOrder checks the order of the fields against the official schemas.
func TestSchemaOrder(t *testing.T) {
	tests := []struct {
		name   string
		doc    any
		schema string
	}{
		{"invoice", Invoice{}, "UBL-Invoice-2.1.xsd"},
		{"credit note", creditNote{}, "UBL-CreditNote-2.1.xsd"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			schema := schemaElements(t, tc.schema)

			// Take the elements the schema knows, in the order of the struct
			var got []string
			for _, f := range declaredFields(tc.doc) {
				element, _, _ := strings.Cut(f.Tag, ",")
				if slices.Contains(schema, element) {
					got = append(got, element)
				}
			}
			require.NotEmpty(t, got)

			// Take the same elements, in the order of the schema
			want := slices.DeleteFunc(schema, func(element string) bool {
				return !slices.Contains(got, element)
			})
			assert.Equal(t, want, got)
		})
	}
}

// TestInvoiceMarshalXML checks that an invoice is written exactly as its fields are.
func TestInvoiceMarshalXML(t *testing.T) {
	tests := []struct {
		name string
		doc  *Invoice
	}{
		{"every field", filledInvoice("Invoice")},
		{"empty", &Invoice{}},
		{"without a root name", filledInvoice("")},
		{"with a root namespace", &Invoice{XMLName: xml.Name{Space: NamespaceUBLInvoice, Local: "Invoice"}}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// A plain invoice without a name would be called after its type
			plain := plainInvoice(*tc.doc)
			if plain.XMLName.Local == "" {
				plain.XMLName.Local = "Invoice"
			}

			// Indented
			want, err := xml.MarshalIndent(plain, "", "  ")
			require.NoError(t, err)
			got, err := xml.MarshalIndent(tc.doc, "", "  ")
			require.NoError(t, err)
			assert.Equal(t, string(want), string(got))

			// Compact, and passed by value
			want, err = xml.Marshal(plain)
			require.NoError(t, err)
			got, err = xml.Marshal(*tc.doc)
			require.NoError(t, err)
			assert.Equal(t, string(want), string(got))
		})
	}

	t.Run("nil", func(t *testing.T) {
		var doc *Invoice
		got, err := xml.Marshal(doc)
		require.NoError(t, err)
		assert.Empty(t, got)
	})
}

// TestCreditNoteMarshalXML checks that a credit note only changes the order.
func TestCreditNoteMarshalXML(t *testing.T) {
	doc := filledInvoice("CreditNote")
	plain, err := xml.MarshalIndent(plainInvoice(*doc), "", "  ")
	require.NoError(t, err)
	got, err := xml.MarshalIndent(doc, "", "  ")
	require.NoError(t, err)

	// The same lines are written, in another order
	assert.NotEqual(t, string(plain), string(got))
	assert.ElementsMatch(t, strings.Split(string(plain), "\n"), strings.Split(string(got), "\n"))

	// Passing it by value makes no difference
	byValue, err := xml.MarshalIndent(*doc, "", "  ")
	require.NoError(t, err)
	assert.Equal(t, string(got), string(byValue))
}

// declaredField is what matters of a field when it is written.
type declaredField struct {
	Name string
	Type string
	Tag  string
}

// declaredFields lists the fields of a struct in order.
func declaredFields(doc any) []declaredField {
	typ := reflect.TypeOf(doc)
	fields := make([]declaredField, 0, typ.NumField())
	for i := range typ.NumField() {
		f := typ.Field(i)
		fields = append(fields, declaredField{f.Name, f.Type.String(), f.Tag.Get("xml")})
	}
	return fields
}

// filledInvoice gives every field a value of its own, under the given root name.
func filledInvoice(root string) *Invoice {
	ui := new(Invoice)
	v := reflect.ValueOf(ui).Elem()
	for i := range v.NumField() {
		fillValue(v.Field(i), v.Type().Field(i).Name)
	}
	ui.XMLName = xml.Name{Local: root}
	return ui
}

// fillValue puts text in the first string found inside v.
func fillValue(v reflect.Value, text string) {
	switch v.Kind() {
	case reflect.String:
		v.SetString(text)
	case reflect.Bool:
		v.SetBool(true)
	case reflect.Int:
		v.SetInt(1)
	case reflect.Pointer:
		v.Set(reflect.New(v.Type().Elem()))
		fillValue(v.Elem(), text)
	case reflect.Slice:
		v.Set(reflect.MakeSlice(v.Type(), 1, 1))
		fillValue(v.Index(0), text)
	case reflect.Struct:
		fillValue(v.Field(0), text)
	}
}

// schemaElements lists the elements a document schema allows, in order.
func schemaElements(t *testing.T, name string) []string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("test", "data", "schema", "maindoc", name))
	require.NoError(t, err)

	var schema struct {
		Elements []struct {
			Ref string `xml:"ref,attr"`
		} `xml:"complexType>sequence>element"`
	}
	err = xml.Unmarshal(data, &schema)
	require.NoError(t, err)

	elements := make([]string, 0, len(schema.Elements))
	for _, e := range schema.Elements {
		elements = append(elements, e.Ref)
	}
	return elements
}
