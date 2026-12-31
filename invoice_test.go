package ubl_test

import (
	"strings"
	"testing"

	ubl "github.com/invopop/gobl.ubl"
	"github.com/invopop/gobl/bill"
	"github.com/invopop/gobl/cal"
	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/org"
	"github.com/invopop/gobl/tax"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestInvoiceHeaders(t *testing.T) {
	t.Run("document type extension", func(t *testing.T) {
		env := loadTestEnvelope(t, "invoice-complete.json")

		inv, ok := env.Extract().(*bill.Invoice)
		assert.True(t, ok)

		out, err := ubl.ExportInvoice(env)
		require.NoError(t, err)

		assert.NoError(t, err)
		assert.Equal(t, "380", out.InvoiceTypeCode.Value)

		inv.Tax = nil
		_, err = ubl.ExportInvoice(env)
		assert.ErrorContains(t, err, "tax: (ext: (untdid-document-type: required.).).")

		inv.Tax = &bill.Tax{
			Ext: tax.MakeExtensions(),
		}
		_, err = ubl.ExportInvoice(env)
		assert.ErrorContains(t, err, "ext: (untdid-document-type: required.).")
	})

	t.Run("format date", func(t *testing.T) {
		env := loadTestEnvelope(t, "invoice-complete.json")

		out, err := ubl.ExportInvoice(env)
		require.NoError(t, err)
		assert.Equal(t, "2024-02-13", out.IssueDate)
	})

	t.Run("tax point conversion", func(t *testing.T) {
		env := loadTestEnvelope(t, "invoice-complete.json")

		inv, ok := env.Extract().(*bill.Invoice)
		require.True(t, ok)

		tests := []struct {
			name string
			key  cbc.Key
			code string
		}{
			{"issue", tax.PointIssue, "3"},
			{"delivery", tax.PointDelivery, "35"},
			{"payment", tax.PointPayment, "432"},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				inv.Tax.Point = tt.key
				out, err := ubl.ExportInvoice(env)
				require.NoError(t, err)
				require.Len(t, out.InvoicePeriod, 1)
				assert.Equal(t, tt.code, out.InvoicePeriod[0].DescriptionCode)
			})
		}

		t.Run("unknown key ignored", func(t *testing.T) {
			inv.Tax.Point = "unknown"
			out, err := ubl.ExportInvoice(env)
			require.NoError(t, err)
			// Period still present from ordering data, but no DescriptionCode
			if len(out.InvoicePeriod) > 0 {
				assert.Empty(t, out.InvoicePeriod[0].DescriptionCode)
			}
		})

		t.Run("nil tax", func(t *testing.T) {
			inv.Tax = nil
			out, err := ubl.ExportInvoice(env)
			// Tax is required for document type, so this will error
			assert.Error(t, err)
			assert.Nil(t, out)
		})
	})

	t.Run("tax point round trip", func(t *testing.T) {
		tests := []struct {
			name string
			key  cbc.Key
			code string
		}{
			{"issue", tax.PointIssue, "3"},
			{"delivery", tax.PointDelivery, "35"},
			{"payment", tax.PointPayment, "432"},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				env := loadTestEnvelope(t, "invoice-complete.json")

				inv, ok := env.Extract().(*bill.Invoice)
				require.True(t, ok)

				inv.Tax.Point = tt.key
				out, err := ubl.ExportInvoice(env)
				require.NoError(t, err)
				require.Len(t, out.InvoicePeriod, 1)
				assert.Equal(t, tt.code, out.InvoicePeriod[0].DescriptionCode)

				// Parse back and verify round-trip
				parsed, err := ubl.Import(out)
				require.NoError(t, err)
				parsedInv, ok := parsed.Extract().(*bill.Invoice)
				require.True(t, ok)
				assert.Equal(t, tt.key, parsedInv.Tax.Point)
			})
		}
	})

	t.Run("invoice number", func(t *testing.T) {
		env := loadTestEnvelope(t, "invoice-complete.json")

		inv, ok := env.Extract().(*bill.Invoice)
		assert.True(t, ok)
		out, err := ubl.ExportInvoice(env)
		require.NoError(t, err)
		assert.Equal(t, "SAMPLE-001", out.ID)

		inv.Series = ""
		out, err = ubl.ExportInvoice(env)
		require.NoError(t, err)
		assert.Equal(t, "001", out.ID)
	})
}

// TestConvertInvoiceUnregisteredRegime ensures conversion does not panic when
// the invoice's tax regime is a valid country code that GOBL has no regime
// definition for (e.g. "LU"). In that case inv.RegimeDef() is nil, and the
// converter must fall back to the nil-safe GetCurrency() accessor instead of
// dereferencing the RegimeDef fields directly.
func TestConvertInvoiceUnregisteredRegime(t *testing.T) {
	env := loadTestEnvelope(t, "invoice-complete.json")

	inv, ok := env.Extract().(*bill.Invoice)
	require.True(t, ok)

	// Luxembourg is a valid ISO country but currently has no GOBL tax regime,
	// so RegimeDef() returns nil. If GOBL later adds an LU regime this test
	// would no longer exercise the nil path, so skip rather than fail.
	inv.Country = "LU"
	if inv.RegimeDef() != nil {
		t.Skip("GOBL now defines an LU regime; RegimeDef() is no longer nil here")
	}

	require.NotPanics(t, func() {
		out, err := ubl.ExportInvoice(env)
		require.NoError(t, err)
		require.NotNil(t, out)
		// With an unknown regime currency, no tax-accounting currency is emitted.
		assert.Empty(t, out.TaxCurrencyCode)
	})
}

// TestDocumentOrder checks the elements that invoices and credit notes place differently.
func TestDocumentOrder(t *testing.T) {
	taxPointDate := func(inv *bill.Invoice) {
		inv.ValueDate = cal.NewDate(2024, 2, 10)
		inv.Notes = []*org.Note{{Text: "A note"}}
	}
	references := func(inv *bill.Invoice) {
		inv.Ordering = &bill.Ordering{
			Contracts:  []*org.DocumentRef{{Code: "CONTRACT-1"}},
			Tender:     []*org.DocumentRef{{Code: "TENDER-1"}},
			Identities: []*org.Identity{{Code: "OBJECT-1"}},
		}
	}

	tests := []struct {
		name   string
		file   string
		change func(inv *bill.Invoice)
		want   []string // the opening tags, in the order they are written
	}{
		{
			"invoice tax point date", "invoice-complete.json", taxPointDate,
			[]string{"<cbc:IssueDate>", "<cbc:InvoiceTypeCode>", "<cbc:Note>", "<cbc:TaxPointDate>", "<cbc:DocumentCurrencyCode>"},
		},
		{
			"credit note tax point date", "credit-note.json", taxPointDate,
			[]string{"<cbc:IssueDate>", "<cbc:TaxPointDate>", "<cbc:CreditNoteTypeCode>", "<cbc:Note>", "<cbc:DocumentCurrencyCode>"},
		},
		{
			"invoice references", "invoice-complete.json", references,
			[]string{"<cac:OriginatorDocumentReference>", "<cac:ContractDocumentReference>", "<cac:AdditionalDocumentReference>", "<cac:AccountingSupplierParty>"},
		},
		{
			"credit note references", "credit-note.json", references,
			[]string{"<cac:ContractDocumentReference>", "<cac:AdditionalDocumentReference>", "<cac:OriginatorDocumentReference>", "<cac:AccountingSupplierParty>"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// Export the changed document
			env := loadTestEnvelope(t, tc.file)
			inv, ok := env.Extract().(*bill.Invoice)
			require.True(t, ok)
			tc.change(inv)
			doc, err := ubl.ExportInvoice(env)
			require.NoError(t, err)

			// Check the order, indented and compact
			indented, err := ubl.Encode(doc)
			require.NoError(t, err)
			assertTagOrder(t, string(indented), tc.want)
			compact, err := ubl.EncodeCompact(doc)
			require.NoError(t, err)
			assertTagOrder(t, string(compact), tc.want)

			// Read it back
			parsed, err := ubl.Decode(indented)
			require.NoError(t, err)
			back, err := ubl.Import(parsed)
			require.NoError(t, err)
			got, ok := back.Extract().(*bill.Invoice)
			require.True(t, ok)
			assert.Equal(t, inv.Type, got.Type)
			assert.Equal(t, inv.ValueDate, got.ValueDate)
			if inv.Ordering != nil && len(inv.Ordering.Tender) > 0 {
				require.NotNil(t, got.Ordering)
				require.Len(t, got.Ordering.Contracts, 1)
				assert.Equal(t, inv.Ordering.Contracts[0].Code, got.Ordering.Contracts[0].Code)
				require.Len(t, got.Ordering.Tender, 1)
				assert.Equal(t, inv.Ordering.Tender[0].Code, got.Ordering.Tender[0].Code)
			}
		})
	}
}

// assertTagOrder checks that each tag is in the document, after the previous one.
func assertTagOrder(t *testing.T, doc string, tags []string) {
	t.Helper()
	last := -1
	for _, tag := range tags {
		at := strings.Index(doc, tag)
		require.NotEqual(t, -1, at, "%s is missing", tag)
		assert.Greater(t, at, last, "%s is out of place", tag)
		last = at
	}
}
