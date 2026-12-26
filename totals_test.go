package ubl_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/invopop/gobl"
	ubl "github.com/invopop/gobl.ubl"
	"github.com/invopop/gobl/bill"
	"github.com/invopop/gobl/catalogues/untdid"
	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/num"
	"github.com/invopop/gobl/org"
	"github.com/invopop/gobl/tax"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewTotals(t *testing.T) {
	t.Run("peppol-1-advance.json", func(t *testing.T) {
		doc := testInvoiceFrom(t, "peppol/peppol-1-advance.json")

		assert.Equal(t, "1620.00", doc.LegalMonetaryTotal.LineExtensionAmount.Value)
		assert.Equal(t, "1620.00", doc.LegalMonetaryTotal.TaxExclusiveAmount.Value)
		assert.Equal(t, "1960.20", doc.LegalMonetaryTotal.TaxInclusiveAmount.Value)
		assert.NotNil(t, doc.LegalMonetaryTotal.PrepaidAmount)
		assert.Equal(t, "196.02", doc.LegalMonetaryTotal.PrepaidAmount.Value)
		assert.NotNil(t, doc.LegalMonetaryTotal.PayableAmount)
		assert.Equal(t, "1764.18", doc.LegalMonetaryTotal.PayableAmount.Value)

		assert.Equal(t, "340.20", doc.TaxTotal[0].TaxAmount.Value)
		assert.Equal(t, "VAT", doc.TaxTotal[0].TaxSubtotal[0].TaxCategory.TaxScheme.ID.Value)
		assert.Equal(t, "21.0", *doc.TaxTotal[0].TaxSubtotal[0].TaxCategory.Percent)
	})

	t.Run("standard_invoice_no_exemption_reason", func(t *testing.T) {
		doc := testInvoiceFrom(t, "peppol/invoice-minimal.json")

		require.Len(t, doc.TaxTotal, 1)
		require.Len(t, doc.TaxTotal[0].TaxSubtotal, 1)
		tc := doc.TaxTotal[0].TaxSubtotal[0].TaxCategory
		assert.Nil(t, tc.TaxExemptionReasonCode)
		assert.Nil(t, tc.TaxExemptionReason)
	})

	t.Run("reverse_charge_exemption_from_tax_notes", func(t *testing.T) {
		doc := testInvoiceFrom(t, "peppol/peppol-reverse-charge.json")

		require.Len(t, doc.TaxTotal, 1)
		require.Len(t, doc.TaxTotal[0].TaxSubtotal, 1)
		tc := doc.TaxTotal[0].TaxSubtotal[0].TaxCategory

		assert.Equal(t, "AE", tc.ID.Value)
		assert.Equal(t, "0", *tc.Percent)
		require.NotNil(t, tc.TaxExemptionReasonCode)
		assert.Equal(t, "VATEX-EU-AE", *tc.TaxExemptionReasonCode)
		require.NotNil(t, tc.TaxExemptionReason)
		assert.Equal(t, "Reverse Charge / Umkehr der Steuerschuld.", *tc.TaxExemptionReason)
	})
}

func TestTaxCategoryName(t *testing.T) {
	doc := mustExportInvoice(t, loadTestEnvelope(t, "invoice-minimal.json"))
	require.Len(t, doc.TaxTotal, 1)
	require.Len(t, doc.TaxTotal[0].TaxSubtotal, 1)
	tc := &doc.TaxTotal[0].TaxSubtotal[0].TaxCategory
	assert.Nil(t, tc.Name, "not exported by default")

	name := "Standard rate"
	tc.Name = &name
	data, err := ubl.EncodeCompact(doc)
	require.NoError(t, err)
	assert.Contains(t, string(data), "<cac:TaxCategory><cbc:ID>S</cbc:ID><cbc:Name>Standard rate</cbc:Name><cbc:Percent>19</cbc:Percent>")

	parsed, err := ubl.Decode(data)
	require.NoError(t, err)
	out, ok := parsed.(*ubl.Invoice)
	require.True(t, ok)
	got := out.TaxTotal[0].TaxSubtotal[0].TaxCategory.Name
	require.NotNil(t, got)
	assert.Equal(t, "Standard rate", *got)
}

func TestParseTaxNotes(t *testing.T) {
	t.Run("reverse_charge", func(t *testing.T) {
		env := parseXMLInvoice(t, "peppol/nbio-stuck-ubl.xml")

		inv, ok := env.Extract().(*bill.Invoice)
		require.True(t, ok)

		require.NotNil(t, inv.Tax)
		require.Len(t, inv.Tax.Notes, 1)

		note := inv.Tax.Notes[0]
		assert.Equal(t, cbc.Code("VAT"), note.Category)
		assert.Equal(t, cbc.Key("reverse-charge"), note.Key)
		assert.Equal(t, "Reverse charge Article 20", note.Text)
		assert.Equal(t, cbc.Code("AE"), note.Ext.Get(untdid.ExtKeyTaxCategory))
	})

	t.Run("standard_no_tax_notes", func(t *testing.T) {
		env := parseXMLInvoice(t, "peppol/base-example.xml")

		inv, ok := env.Extract().(*bill.Invoice)
		require.True(t, ok)

		if inv.Tax != nil {
			assert.Empty(t, inv.Tax.Notes)
		}
	})
}

func TestZeroBaseTaxableAmount(t *testing.T) {
	assertZeroSubtotal := func(t *testing.T, doc *ubl.Invoice) {
		t.Helper()
		require.Len(t, doc.TaxTotal, 1)
		require.Len(t, doc.TaxTotal[0].TaxSubtotal, 2)

		var zeroSubtotal *ubl.TaxSubtotal
		for i := range doc.TaxTotal[0].TaxSubtotal {
			st := &doc.TaxTotal[0].TaxSubtotal[i]
			if st.TaxCategory.ID != nil && st.TaxCategory.ID.Value == "Z" {
				zeroSubtotal = st
				break
			}
		}
		require.NotNil(t, zeroSubtotal)
		require.NotNil(t, zeroSubtotal.TaxableAmount.CurrencyID)
		assert.Equal(t, "EUR", *zeroSubtotal.TaxableAmount.CurrencyID)
		assert.Equal(t, "0.00", zeroSubtotal.TaxableAmount.Value)
		assert.Equal(t, "0.00", zeroSubtotal.TaxAmount.Value)

		data, err := ubl.EncodeCompact(doc)
		require.NoError(t, err)
		xmlStr := string(data)
		assert.NotContains(t, xmlStr, "<cbc:TaxableAmount></cbc:TaxableAmount>")
		assert.Contains(t, xmlStr, `<cbc:TaxableAmount currencyID="EUR">0.00</cbc:TaxableAmount>`)

		parsed, err := ubl.Decode(data)
		require.NoError(t, err)
		out, ok := parsed.(*ubl.Invoice)
		require.True(t, ok)
		require.Len(t, out.TaxTotal[0].TaxSubtotal, 2)
		var decodedZero *ubl.TaxSubtotal
		for i := range out.TaxTotal[0].TaxSubtotal {
			st := &out.TaxTotal[0].TaxSubtotal[i]
			if st.TaxCategory.ID != nil && st.TaxCategory.ID.Value == "Z" {
				decodedZero = st
				break
			}
		}
		require.NotNil(t, decodedZero)
		assert.Equal(t, "0.00", decodedZero.TaxableAmount.Value)
		require.NotNil(t, decodedZero.TaxableAmount.CurrencyID)
		assert.Equal(t, "EUR", *decodedZero.TaxableAmount.CurrencyID)
	}

	buildZeroLineEnvelope := func(t *testing.T) *gobl.Envelope {
		t.Helper()
		env := loadTestEnvelope(t, "invoice-minimal.json")
		inv, ok := env.Extract().(*bill.Invoice)
		require.True(t, ok)

		inv.Lines = append(inv.Lines, &bill.Line{
			Quantity: num.MakeAmount(0, 0),
			Item: &org.Item{
				Name:  "Free sample",
				Price: num.NewAmount(0, 0),
			},
			Taxes: tax.Set{
				{
					Category: tax.CategoryVAT,
					Key:      tax.KeyZero,
				},
			},
		})
		require.NoError(t, env.Calculate())
		return env
	}

	t.Run("zero_base_unscaled_json", func(t *testing.T) {
		env := buildZeroLineEnvelope(t)
		raw, err := json.Marshal(env)
		require.NoError(t, err)

		// Reproduce pre-calculated GOBL JSON where a zero base is serialized as "0"
		// (unmarshaling into the zero-value num.Amount{} with exp 0).
		unscaled := strings.Replace(string(raw), `"base":"0.00"`, `"base":"0"`, 1)
		require.Contains(t, unscaled, `"base":"0"`)

		var parsedEnv gobl.Envelope
		require.NoError(t, json.Unmarshal([]byte(unscaled), &parsedEnv))
		inv, ok := parsedEnv.Extract().(*bill.Invoice)
		require.True(t, ok)

		var zeroRate *tax.RateTotal
		for _, cat := range inv.Totals.Taxes.Categories {
			for _, r := range cat.Rates {
				if r.Key == tax.KeyZero {
					zeroRate = r
				}
			}
		}
		require.NotNil(t, zeroRate)
		assert.Equal(t, num.Amount{}, zeroRate.Base)

		doc, err := ubl.ExportInvoice(&parsedEnv)
		require.NoError(t, err)
		assertZeroSubtotal(t, doc)
	})

	t.Run("zero_base_rescaled", func(t *testing.T) {
		env := buildZeroLineEnvelope(t)
		doc, err := ubl.ExportInvoice(env)
		require.NoError(t, err)
		assertZeroSubtotal(t, doc)
	})
}
